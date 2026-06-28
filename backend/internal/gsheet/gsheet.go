// Package gsheet implements Google Sheets ingestion: fetch rows via the Sheets API,
// stage in ClickHouse, then truncate the target and insert from the stage table.
package gsheet

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/sangam/sangam/backend/internal/ch"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

const (
	defaultTargetDB = "gsheet_sink"
	defaultStageDB  = "gsheet_stage"
	defaultRefresh  = 60 // minutes
)

// DescribeInput previews a spreadsheet tab.
type DescribeInput struct {
	SpreadsheetID string `json:"spreadsheet_id"`
	SheetName     string `json:"sheet_name"`
	Range         string `json:"range"` // optional A1 suffix after sheet name
}

// DescribeResult is inferred schema + sample rows from the sheet header row.
type DescribeResult struct {
	SpreadsheetID string              `json:"spreadsheet_id"`
	SheetName     string              `json:"sheet_name"`
	Range         string              `json:"range"`
	Columns       []ch.InferredColumn `json:"columns"`
	Preview       []map[string]string `json:"preview"`
	RowCount      int                 `json:"row_count"`
}

// PipelineInput is the wizard payload stored in pipelines.source_config.
type PipelineInput struct {
	PipelineName       string              `json:"pipeline_name"`
	ConnectionID       string              `json:"connection_id"`
	SpreadsheetID      string              `json:"spreadsheet_id"`
	SheetName          string              `json:"sheet_name"`
	Range              string              `json:"range"`
	TargetDatabase     string              `json:"target_database"`
	TargetTable        string              `json:"target_table"`
	StageDatabase      string              `json:"stage_database"`
	OrderBy            string              `json:"order_by"`
	Schema             []ch.InferredColumn `json:"schema"`
	RefreshIntervalMin int                 `json:"refresh_interval_min"`
}

// PipelinePlan is DDL output for create.
type PipelinePlan struct {
	TargetTableSQL string `json:"target_table_sql"`
	StageTableSQL  string `json:"stage_table_sql"`
	TargetTable    string `json:"target_table"`
	StageTable     string `json:"stage_table"`
}

var spreadsheetIDRe = regexp.MustCompile(`/spreadsheets/d/([a-zA-Z0-9-_]+)`)

// ParseSpreadsheetID extracts an ID from a URL or returns the input when already an ID.
func ParseSpreadsheetID(raw string) string {
	raw = strings.TrimSpace(raw)
	if m := spreadsheetIDRe.FindStringSubmatch(raw); len(m) == 2 {
		return m[1]
	}
	return raw
}

// NewSheetsService builds an authenticated Sheets API client from service-account JSON.
func NewSheetsService(ctx context.Context, credentialsJSON []byte) (*sheets.Service, string, error) {
	cfg, err := google.JWTConfigFromJSON(credentialsJSON, sheets.SpreadsheetsReadonlyScope)
	if err != nil {
		return nil, "", fmt.Errorf("parse service account json: %w", err)
	}
	email := ""
	var meta struct {
		ClientEmail string `json:"client_email"`
	}
	if json.Unmarshal(credentialsJSON, &meta) == nil {
		email = meta.ClientEmail
	}
	svc, err := sheets.NewService(ctx, option.WithTokenSource(cfg.TokenSource(ctx)))
	if err != nil {
		return nil, "", fmt.Errorf("create sheets client: %w", err)
	}
	return svc, email, nil
}

func readRange(in DescribeInput) string {
	sheet := strings.TrimSpace(in.SheetName)
	if sheet == "" {
		sheet = "Sheet1"
	}
	if r := strings.TrimSpace(in.Range); r != "" {
		if strings.Contains(r, "!") {
			return r
		}
		return sheet + "!" + r
	}
	return sheet
}

// Describe fetches the header row and a sample of data rows to infer column types.
func Describe(ctx context.Context, credentialsJSON []byte, in DescribeInput) (DescribeResult, error) {
	svc, _, err := NewSheetsService(ctx, credentialsJSON)
	if err != nil {
		return DescribeResult{}, err
	}
	spreadsheetID := ParseSpreadsheetID(in.SpreadsheetID)
	if spreadsheetID == "" {
		return DescribeResult{}, fmt.Errorf("spreadsheet_id is required")
	}
	rng := readRange(in)
	resp, err := svc.Spreadsheets.Values.Get(spreadsheetID, rng).Context(ctx).Do()
	if err != nil {
		return DescribeResult{}, fmt.Errorf("fetch sheet values: %w", err)
	}
	if len(resp.Values) == 0 {
		return DescribeResult{}, fmt.Errorf("sheet is empty")
	}
	headers := rowToStrings(resp.Values[0])
	if len(headers) == 0 {
		return DescribeResult{}, fmt.Errorf("header row is empty")
	}
	cols := make([]string, len(headers))
	for i, h := range headers {
		cols[i] = sanitizeColumn(h, i)
	}
	dataRows := resp.Values[1:]
	if len(dataRows) > 200 {
		dataRows = dataRows[:200]
	}
	schema := inferSchema(cols, dataRows)
	preview := make([]map[string]string, 0, minInt(10, len(dataRows)))
	for _, row := range dataRows[:minInt(10, len(dataRows))] {
		m := make(map[string]string, len(cols))
		cells := rowToStrings(row)
		for i, col := range cols {
			if i < len(cells) {
				m[col] = cells[i]
			}
		}
		preview = append(preview, m)
	}
	return DescribeResult{
		SpreadsheetID: spreadsheetID,
		SheetName:     strings.TrimSpace(in.SheetName),
		Range:         rng,
		Columns:       schema,
		Preview:       preview,
		RowCount:      len(resp.Values) - 1,
	}, nil
}

// GeneratePlan emits CREATE TABLE statements for target + stage MergeTree tables.
func GeneratePlan(in PipelineInput) PipelinePlan {
	if in.TargetDatabase == "" {
		in.TargetDatabase = defaultTargetDB
	}
	if in.StageDatabase == "" {
		in.StageDatabase = defaultStageDB
	}
	if in.RefreshIntervalMin <= 0 {
		in.RefreshIntervalMin = defaultRefresh
	}
	if strings.TrimSpace(in.OrderBy) == "" {
		in.OrderBy = "tuple()"
	}
	target := fmt.Sprintf("%s.%s", quoteIdent(in.TargetDatabase), quoteIdent(in.TargetTable))
	stage := fmt.Sprintf("%s.%s", quoteIdent(in.StageDatabase), quoteIdent(in.PipelineName))
	cols := buildColumnDDL(in.Schema)
	orderBy := in.OrderBy
	if isBareIdent(orderBy) {
		orderBy = quoteIdent(orderBy)
	}
	targetSQL := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s\n(\n%s\n) ENGINE = MergeTree\nORDER BY %s",
		target, cols, orderBy,
	)
	stageSQL := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s\n(\n%s\n) ENGINE = MergeTree\nORDER BY tuple()",
		stage, cols,
	)
	return PipelinePlan{
		TargetTableSQL: targetSQL,
		StageTableSQL:  stageSQL,
		TargetTable:    in.TargetDatabase + "." + in.TargetTable,
		StageTable:     in.StageDatabase + "." + in.PipelineName,
	}
}

func buildColumnDDL(schema []ch.InferredColumn) string {
	if len(schema) == 0 {
		return "  `value` Nullable(String)"
	}
	parts := make([]string, 0, len(schema)+1)
	for _, c := range schema {
		typ := c.Type
		if typ == "" {
			typ = "Nullable(String)"
		}
		if !strings.HasPrefix(typ, "Nullable(") {
			typ = "Nullable(" + typ + ")"
		}
		parts = append(parts, fmt.Sprintf("  %s %s", quoteIdent(c.Name), typ))
	}
	parts = append(parts, "  `_ingested_at` DateTime64(3) DEFAULT now64(3)")
	return strings.Join(parts, ",\n")
}

func inferSchema(cols []string, rows [][]interface{}) []ch.InferredColumn {
	out := make([]ch.InferredColumn, len(cols))
	for i, name := range cols {
		typ := "String"
		for _, row := range rows {
			cells := rowToStrings(row)
			if i >= len(cells) || strings.TrimSpace(cells[i]) == "" {
				continue
			}
			typ = mergeType(typ, inferCellType(cells[i]))
		}
		out[i] = ch.InferredColumn{Name: name, Type: "Nullable(" + typ + ")"}
	}
	return out
}

func inferCellType(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "String"
	}
	if _, err := strconv.ParseInt(s, 10, 64); err == nil {
		return "Int64"
	}
	if _, err := strconv.ParseFloat(s, 64); err == nil {
		return "Float64"
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil && t.Year() > 1 {
		return "DateTime64(3)"
	}
	if _, err := time.Parse("2006-01-02", s); err == nil {
		return "Date"
	}
	return "String"
}

func mergeType(a, b string) string {
	if a == b {
		return a
	}
	rank := map[string]int{"String": 4, "Float64": 3, "Int64": 2, "Date": 1, "DateTime64(3)": 1}
	if rank[a] >= rank[b] {
		return a
	}
	return b
}

func rowToStrings(row []interface{}) []string {
	out := make([]string, len(row))
	for i, v := range row {
		out[i] = fmt.Sprint(v)
	}
	return out
}

func sanitizeColumn(name string, idx int) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Sprintf("col_%d", idx+1)
	}
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return '_'
	}, name)
	if name[0] >= '0' && name[0] <= '9' {
		name = "c_" + name
	}
	return name
}

func quoteIdent(s string) string {
	return "`" + strings.ReplaceAll(s, "`", "``") + "`"
}

func isBareIdent(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || strings.Contains(s, "(") || strings.Contains(s, ",") {
		return false
	}
	return true
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
