package kafka

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

const defaultSampleIntervalMin = 5

// PipelineInput is the persisted source_config for a Kafka pipeline.
type PipelineInput struct {
	DDLInput
	SampleIntervalMin int `json:"sample_interval_min"`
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
	if in.PipelineName == "" {
		in.PipelineName = p.Name
	}
	if in.TargetDatabase == "" {
		in.TargetDatabase = p.TargetDatabase
	}
	if in.TargetTable == "" {
		in.TargetTable = p.TargetTable
	}
	return in, nil
}

// DriftDue reports whether a Kafka pipeline is due for schema re-sampling.
func DriftDue(p store.Pipeline, in PipelineInput) bool {
	if p.IsPaused {
		return false
	}
	interval := time.Duration(in.SampleIntervalMin) * time.Minute
	if interval <= 0 {
		interval = time.Duration(defaultSampleIntervalMin) * time.Minute
	}
	if p.LastSyncedAt == nil {
		return true
	}
	return time.Since(*p.LastSyncedAt) >= interval
}

// RunDriftCheck is the River job entrypoint for one Kafka pipeline.
func RunDriftCheck(ctx context.Context, db *store.DB, chMgr *ch.Manager, pipelineID string) error {
	id, err := ulid.Parse(pipelineID)
	if err != nil {
		return err
	}
	p, err := db.GetPipeline(ctx, id)
	if err != nil {
		return err
	}
	if p.IsPaused || p.SourceKind != "kafka" {
		return nil
	}
	in, err := ConfigFromPipeline(p)
	if err != nil {
		return err
	}
	if in.Bootstrap == "" || in.Topic == "" {
		return fmt.Errorf("pipeline %s missing bootstrap or topic", p.Name)
	}

	sample, err := SampleTopic(ctx, in.Bootstrap, in.Topic, 20)
	if err != nil {
		return fmt.Errorf("sample topic: %w", err)
	}
	if sample.JSONMode {
		// Nested JSON payloads use the opaque raw-column path; drift diff is deferred.
		return db.UpdatePipelineLastSynced(ctx, id, time.Now().UTC())
	}

	fp := schemaFingerprint(sample.Schema)
	schemaJSON, err := json.Marshal(sample.Schema)
	if err != nil {
		return err
	}

	prev, err := db.GetLatestSchemaSample(ctx, id)
	if store.IsNotFound(err) {
		return recordSample(ctx, db, id, fp, schemaJSON, len(sample.Messages))
	}
	if err != nil {
		return err
	}
	if prev.SchemaFingerprint == fp {
		return db.UpdatePipelineLastSynced(ctx, id, time.Now().UTC())
	}

	added := diffAddedFields(prev.SchemaJSON, sample.Schema)
	client := chMgr.Client()
	for _, f := range added {
		resolution := "pending"
		if client != nil && in.TargetDatabase != "" && in.TargetTable != "" {
			colType := driftColumnType(f)
			alter := fmt.Sprintf(
				"ALTER TABLE %s.%s ADD COLUMN IF NOT EXISTS %s %s",
				quoteIdent(in.TargetDatabase), quoteIdent(in.TargetTable), quoteIdent(f.Name), colType,
			)
			if err := client.Exec(ctx, alter, "pipeline-kafka-drift", id.String()); err == nil {
				resolution = "auto_applied"
				after, _ := json.Marshal(map[string]string{
					"change_kind": "field_added",
					"field_path":  f.Name,
					"new_type":    f.Type,
					"alter":       alter,
				})
				_ = db.InsertAuditLog(ctx, ulid.New(), nil, "system", "",
					"pipeline.drift.auto_apply", "pipeline", id.String(),
					"", "", "", nil, after)
			}
		}
		if err := db.InsertDriftEvent(ctx, store.DriftEvent{
			ID:         ulid.New(),
			PipelineID: id,
			DetectedAt: time.Now().UTC(),
			ChangeKind: "field_added",
			FieldPath:  f.Name,
			NewType:    f.Type,
			Resolution: resolution,
		}); err != nil {
			return err
		}
	}

	if err := recordSample(ctx, db, id, fp, schemaJSON, len(sample.Messages)); err != nil {
		return err
	}
	return db.UpdatePipelineLastSynced(ctx, id, time.Now().UTC())
}

func recordSample(ctx context.Context, db *store.DB, pipelineID ulid.ID, fp string, schemaJSON []byte, sampleSize int) error {
	if err := db.InsertSchemaSample(ctx, store.SchemaSample{
		ID:                ulid.New(),
		PipelineID:        pipelineID,
		SampledAt:         time.Now().UTC(),
		SchemaFingerprint: fp,
		SchemaJSON:        schemaJSON,
		SampleSize:        sampleSize,
	}); err != nil {
		return err
	}
	return db.UpdatePipelineLastSynced(ctx, pipelineID, time.Now().UTC())
}

func schemaFingerprint(schema []InferredField) string {
	b, _ := json.Marshal(schema)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func diffAddedFields(prevJSON json.RawMessage, current []InferredField) []InferredField {
	var prev []InferredField
	if len(prevJSON) > 0 {
		_ = json.Unmarshal(prevJSON, &prev)
	}
	seen := make(map[string]struct{}, len(prev))
	for _, f := range prev {
		seen[f.Name] = struct{}{}
	}
	var added []InferredField
	for _, f := range current {
		if _, ok := seen[f.Name]; !ok {
			added = append(added, f)
		}
	}
	return added
}

func driftColumnType(f InferredField) string {
	base := stripNullable(f.Type)
	if base == "" {
		base = "String"
	}
	if strings.HasPrefix(base, "Nullable(") {
		return base
	}
	return "Nullable(" + base + ")"
}
