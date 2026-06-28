package s3

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// Sync appends rows from matched S3 files into the sink table using the
// pipeline's configured upsert strategy and ETag file index.
func Sync(ctx context.Context, client *ch.Client, db *store.DB, p store.Pipeline, in PipelineInput) error {
	return Ingest(ctx, client, db, p, in)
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
	if in.Path == "" {
		in.Path = in.PathPattern
	}
	if in.PathPattern == "" {
		in.PathPattern = in.Path
	}
	if in.TargetTable == "" {
		in.TargetTable = p.TargetTable
	}
	if in.SinkDB == "" {
		in.SinkDB = p.TargetDatabase
	}
	if in.PipelineName == "" {
		in.PipelineName = p.Name
	}
	if in.Mode == "" {
		if p.Mode == "view" {
			in.Mode = "view"
		} else {
			in.Mode = "sink"
		}
	}
	if in.UpsertStrategy == "" {
		switch p.Mode {
		case "replace":
			in.UpsertStrategy = StrategyReplaceByPK
		default:
			in.UpsertStrategy = StrategyAppendOnly
		}
	}
	return in, nil
}

// ResolveCredentials fills endpoint/region/keys from a registered bucket when bucket_id is set.
func ResolveCredentials(ctx context.Context, db *store.DB, decrypt func([]byte) (string, error), in *PipelineInput) error {
	if in == nil || in.BucketID == "" {
		return nil
	}
	id, err := ulid.Parse(in.BucketID)
	if err != nil {
		return fmt.Errorf("invalid bucket_id: %w", err)
	}
	b, err := db.GetS3Bucket(ctx, id)
	if err != nil {
		return err
	}
	if in.Endpoint == "" {
		in.Endpoint = b.Endpoint
	}
	if in.Region == "" {
		in.Region = b.Region
	}
	if in.AccessKeyID == "" {
		in.AccessKeyID = b.AccessKeyID
	}
	if in.SecretAccessKey == "" && len(b.SecretAccessKeyEnc) > 0 && decrypt != nil {
		sk, err := decrypt(b.SecretAccessKeyEnc)
		if err != nil {
			return err
		}
		in.SecretAccessKey = sk
	}
	if in.Path != "" && b.Bucket != "" && b.Bucket != CredentialProfileBucket {
		if !strings.Contains(in.Path, b.Bucket) {
			// Leave ad-hoc full URLs untouched.
		}
	}
	return nil
}

// RefreshDue reports whether a sink pipeline is due for refresh based on its interval.
func RefreshDue(p store.Pipeline, in PipelineInput) bool {
	if p.IsPaused || strings.EqualFold(in.Mode, "view") {
		return false
	}
	interval := time.Duration(in.RefreshIntervalMin) * time.Minute
	if interval <= 0 {
		interval = time.Duration(defaultRefreshMin) * time.Minute
	}
	if p.LastSyncedAt == nil {
		return true
	}
	return time.Since(*p.LastSyncedAt) >= interval
}

// RunRefresh is the River job entrypoint for one S3 pipeline.
func RunRefresh(ctx context.Context, db *store.DB, chMgr *ch.Manager, pipelineID string) error {
	id, err := ulid.Parse(pipelineID)
	if err != nil {
		return err
	}
	p, err := db.GetPipeline(ctx, id)
	if err != nil {
		return err
	}
	if p.IsPaused || p.SourceKind != "s3" {
		return nil
	}
	in, err := ConfigFromPipeline(p)
	if err != nil {
		return err
	}
	if strings.EqualFold(in.Mode, "view") {
		return nil
	}
	if err := ResolveCredentials(ctx, db, chMgr.DecryptPassword, &in); err != nil {
		return err
	}
	client := chMgr.Client()
	if err := Sync(ctx, client, db, p, in); err != nil {
		return err
	}
	return db.UpdatePipelineLastSynced(ctx, id, time.Now().UTC())
}
