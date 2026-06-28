package gsheet

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// Sync fetches the sheet, loads the stage table, truncates the target, and copies from stage.
func Sync(ctx context.Context, client *ch.Client, credentialsJSON []byte, p store.Pipeline, in PipelineInput) (int64, error) {
	if client == nil {
		return 0, fmt.Errorf("clickhouse unreachable")
	}
	svc, _, err := NewSheetsService(ctx, credentialsJSON)
	if err != nil {
		return 0, err
	}
	spreadsheetID := ParseSpreadsheetID(in.SpreadsheetID)
	rng := readRange(DescribeInput{SpreadsheetID: spreadsheetID, SheetName: in.SheetName, Range: in.Range})
	resp, err := svc.Spreadsheets.Values.Get(spreadsheetID, rng).Context(ctx).Do()
	if err != nil {
		return 0, fmt.Errorf("fetch sheet: %w", err)
	}
	if len(resp.Values) < 2 {
		return 0, nil
	}
	headers := rowToStrings(resp.Values[0])
	cols := make([]string, len(headers))
	for i, h := range headers {
		cols[i] = sanitizeColumn(h, i)
	}
	if len(in.Schema) > 0 {
		cols = columnNames(in.Schema)
	}
	dataRows := resp.Values[1:]
	stageDB := in.StageDatabase
	if stageDB == "" {
		stageDB = defaultStageDB
	}
	stageTable := in.PipelineName
	targetDB := in.TargetDatabase
	if targetDB == "" {
		targetDB = defaultTargetDB
	}
	targetTable := in.TargetTable

	stageFull := quoteIdent(stageDB) + "." + quoteIdent(stageTable)
	targetFull := quoteIdent(targetDB) + "." + quoteIdent(targetTable)

	if err := client.Exec(ctx, "TRUNCATE TABLE "+stageFull, "gsheet-stage-truncate", p.ID.String()); err != nil {
		return 0, fmt.Errorf("truncate stage: %w", err)
	}

	chCols := quotedColumns(cols)
	rows := make([][]any, 0, len(dataRows))
	for _, raw := range dataRows {
		cells := rowToStrings(raw)
		row := make([]any, len(cols))
		for i, col := range cols {
			val := ""
			if i < len(cells) {
				val = cells[i]
			}
			row[i] = coerceValue(val, columnType(in.Schema, col))
		}
		rows = append(rows, row)
	}
	if len(rows) > 0 {
		if _, err := client.InsertRows(ctx, stageDB, stageTable, chCols, rows, "gsheet-stage-insert", p.ID.String()); err != nil {
			return 0, fmt.Errorf("insert stage: %w", err)
		}
	}
	if err := client.Exec(ctx, "TRUNCATE TABLE "+targetFull, "gsheet-target-truncate", p.ID.String()); err != nil {
		return 0, fmt.Errorf("truncate target: %w", err)
	}
	if len(rows) > 0 {
		insertSQL := fmt.Sprintf("INSERT INTO %s (%s) SELECT %s FROM %s", targetFull, strings.Join(chCols, ", "), strings.Join(chCols, ", "), stageFull)
		if err := client.Exec(ctx, insertSQL, "gsheet-target-insert", p.ID.String()); err != nil {
			return 0, fmt.Errorf("copy stage to target: %w", err)
		}
	}
	return int64(len(rows)), nil
}

// ConfigFromPipeline unmarshals PipelineInput from a pipeline row.
func ConfigFromPipeline(p store.Pipeline) (PipelineInput, error) {
	var in PipelineInput
	if len(p.SourceConfig) == 0 {
		return in, fmt.Errorf("empty source_config")
	}
	if err := json.Unmarshal(p.SourceConfig, &in); err != nil {
		return in, err
	}
	if in.TargetDatabase == "" {
		in.TargetDatabase = p.TargetDatabase
	}
	if in.TargetTable == "" {
		in.TargetTable = p.TargetTable
	}
	if in.PipelineName == "" {
		in.PipelineName = p.Name
	}
	return in, nil
}

// RefreshDue reports whether a pipeline is due for refresh based on its interval.
func RefreshDue(p store.Pipeline, in PipelineInput) bool {
	if p.IsPaused {
		return false
	}
	interval := time.Duration(in.RefreshIntervalMin) * time.Minute
	if interval <= 0 {
		interval = time.Duration(defaultRefresh) * time.Minute
	}
	if p.LastSyncedAt == nil {
		return true
	}
	return time.Since(*p.LastSyncedAt) >= interval
}

func columnNames(schema []ch.InferredColumn) []string {
	out := make([]string, len(schema))
	for i, c := range schema {
		out[i] = c.Name
	}
	return out
}

func quotedColumns(cols []string) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = quoteIdent(c)
	}
	return out
}

func columnType(schema []ch.InferredColumn, name string) string {
	for _, c := range schema {
		if c.Name == name {
			t := c.Type
			t = strings.TrimPrefix(t, "Nullable(")
			t = strings.TrimSuffix(t, ")")
			return t
		}
	}
	return "String"
}

func coerceValue(val, typ string) any {
	val = strings.TrimSpace(val)
	if val == "" {
		return nil
	}
	switch {
	case strings.HasPrefix(typ, "Int"):
		if n, err := strconv.ParseInt(val, 10, 64); err == nil {
			return n
		}
	case strings.HasPrefix(typ, "Float"):
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
	case strings.HasPrefix(typ, "DateTime"):
		if t, err := time.Parse(time.RFC3339, val); err == nil {
			return t
		}
		if t, err := time.Parse("2006-01-02 15:04:05", val); err == nil {
			return t
		}
	case typ == "Date":
		if t, err := time.Parse("2006-01-02", val); err == nil {
			return t
		}
	}
	return val
}

// RunRefresh is the River job entrypoint for one gsheet pipeline.
func RunRefresh(ctx context.Context, db *store.DB, chMgr *ch.Manager, decrypt func([]byte) (string, error), pipelineID string) error {
	id, err := ulid.Parse(pipelineID)
	if err != nil {
		return err
	}
	p, err := db.GetPipeline(ctx, id)
	if err != nil {
		return err
	}
	if p.IsPaused || p.SourceKind != "gsheet" {
		return nil
	}
	in, err := ConfigFromPipeline(p)
	if err != nil {
		return err
	}
	connID, err := ulid.Parse(in.ConnectionID)
	if err != nil {
		return fmt.Errorf("invalid connection_id: %w", err)
	}
	conn, err := db.GetGoogleSheetsConnection(ctx, connID)
	if err != nil {
		return err
	}
	plain, err := decrypt(conn.CredentialsEnc)
	if err != nil {
		return err
	}
	client := chMgr.Client()
	if _, err := Sync(ctx, client, []byte(plain), p, in); err != nil {
		return err
	}
	return db.UpdatePipelineLastSynced(ctx, id, time.Now().UTC())
}
