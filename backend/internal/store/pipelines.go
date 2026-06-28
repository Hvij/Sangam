package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/sangam/sangam/backend/internal/ulid"
)

// KafkaBroker is a registered Kafka broker.
type KafkaBroker struct {
	ID               ulid.ID
	Name             string
	BootstrapServers string
	SASLMechanism    string
	SASLUsername     string
	SASLPassword     []byte
	TLSEnabled       bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// S3Bucket is a registered S3 bucket.
type S3Bucket struct {
	ID                 ulid.ID
	Name               string
	Endpoint           string
	Region             string
	Bucket             string
	AccessKeyID        string
	SecretAccessKeyEnc []byte
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// Pipeline is a Kafka or S3 ingestion pipeline.
type Pipeline struct {
	ID                   ulid.ID
	Name                 string
	SourceKind           string
	SourceConfig         json.RawMessage
	TargetDatabase       string
	TargetTable          string
	KafkaEngineTableName string
	MVName               string
	Mode                 string
	IsPaused             bool
	CreatedBy            string
	LastSyncedAt         *time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// ListKafkaBrokers returns all brokers.
func (db *DB) ListKafkaBrokers(ctx context.Context) ([]KafkaBroker, error) {
	rows, err := db.pool.Query(ctx, `
SELECT id, name, bootstrap_servers, sasl_mechanism, sasl_username, sasl_password_encrypted,
  tls_enabled, created_at, updated_at
FROM kafka_brokers ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KafkaBroker
	for rows.Next() {
		var b KafkaBroker
		if err := rows.Scan(&b.ID, &b.Name, &b.BootstrapServers, &b.SASLMechanism, &b.SASLUsername,
			&b.SASLPassword, &b.TLSEnabled, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// GetKafkaBroker loads a broker.
func (db *DB) GetKafkaBroker(ctx context.Context, id ulid.ID) (KafkaBroker, error) {
	var b KafkaBroker
	err := db.pool.QueryRow(ctx, `
SELECT id, name, bootstrap_servers, sasl_mechanism, sasl_username, sasl_password_encrypted,
  tls_enabled, created_at, updated_at
FROM kafka_brokers WHERE id = $1`, id[:]).Scan(
		&b.ID, &b.Name, &b.BootstrapServers, &b.SASLMechanism, &b.SASLUsername,
		&b.SASLPassword, &b.TLSEnabled, &b.CreatedAt, &b.UpdatedAt,
	)
	return b, err
}

// CreateKafkaBroker inserts a broker.
func (db *DB) CreateKafkaBroker(ctx context.Context, b KafkaBroker) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO kafka_brokers (id, name, bootstrap_servers, sasl_mechanism, sasl_username, sasl_password_encrypted, tls_enabled)
VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		b.ID[:], b.Name, b.BootstrapServers, b.SASLMechanism, b.SASLUsername, b.SASLPassword, b.TLSEnabled)
	return err
}

// DeleteKafkaBroker removes a broker.
func (db *DB) DeleteKafkaBroker(ctx context.Context, id ulid.ID) error {
	_, err := db.pool.Exec(ctx, `DELETE FROM kafka_brokers WHERE id = $1`, id[:])
	return err
}

// ListS3Buckets returns all buckets.
func (db *DB) ListS3Buckets(ctx context.Context) ([]S3Bucket, error) {
	rows, err := db.pool.Query(ctx, `
SELECT id, name, endpoint, region, bucket, access_key_id, secret_access_key_encrypted, created_at, updated_at
FROM s3_buckets ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []S3Bucket
	for rows.Next() {
		var b S3Bucket
		if err := rows.Scan(&b.ID, &b.Name, &b.Endpoint, &b.Region, &b.Bucket, &b.AccessKeyID,
			&b.SecretAccessKeyEnc, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// GetS3Bucket loads a bucket.
func (db *DB) GetS3Bucket(ctx context.Context, id ulid.ID) (S3Bucket, error) {
	var b S3Bucket
	err := db.pool.QueryRow(ctx, `
SELECT id, name, endpoint, region, bucket, access_key_id, secret_access_key_encrypted, created_at, updated_at
FROM s3_buckets WHERE id = $1`, id[:]).Scan(
		&b.ID, &b.Name, &b.Endpoint, &b.Region, &b.Bucket, &b.AccessKeyID,
		&b.SecretAccessKeyEnc, &b.CreatedAt, &b.UpdatedAt,
	)
	return b, err
}

// CreateS3Bucket inserts a bucket.
func (db *DB) CreateS3Bucket(ctx context.Context, b S3Bucket) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO s3_buckets (id, name, endpoint, region, bucket, access_key_id, secret_access_key_encrypted)
VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		b.ID[:], b.Name, b.Endpoint, b.Region, b.Bucket, b.AccessKeyID, b.SecretAccessKeyEnc)
	return err
}

// DeleteS3Bucket removes a bucket.
func (db *DB) DeleteS3Bucket(ctx context.Context, id ulid.ID) error {
	_, err := db.pool.Exec(ctx, `DELETE FROM s3_buckets WHERE id = $1`, id[:])
	return err
}

// ListPipelines lists pipelines, optionally filtered by source_kind.
func (db *DB) ListPipelines(ctx context.Context, sourceKind string) ([]Pipeline, error) {
	q := `
SELECT id, name, source_kind, source_config, target_database, target_table, kafka_engine_table_name,
  mv_name, mode, is_paused, created_by, last_synced_at, created_at, updated_at
FROM pipelines`
	args := []interface{}{}
	if sourceKind != "" {
		q += ` WHERE source_kind = $1`
		args = append(args, sourceKind)
	}
	q += ` ORDER BY name`
	rows, err := db.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Pipeline
	for rows.Next() {
		var p Pipeline
		if err := rows.Scan(&p.ID, &p.Name, &p.SourceKind, &p.SourceConfig, &p.TargetDatabase, &p.TargetTable,
			&p.KafkaEngineTableName, &p.MVName, &p.Mode, &p.IsPaused, &p.CreatedBy,
			&p.LastSyncedAt, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetPipeline loads one pipeline.
func (db *DB) GetPipeline(ctx context.Context, id ulid.ID) (Pipeline, error) {
	var p Pipeline
	err := db.pool.QueryRow(ctx, `
SELECT id, name, source_kind, source_config, target_database, target_table, kafka_engine_table_name,
  mv_name, mode, is_paused, created_by, last_synced_at, created_at, updated_at
FROM pipelines WHERE id = $1`, id[:]).Scan(
		&p.ID, &p.Name, &p.SourceKind, &p.SourceConfig, &p.TargetDatabase, &p.TargetTable,
		&p.KafkaEngineTableName, &p.MVName, &p.Mode, &p.IsPaused, &p.CreatedBy,
		&p.LastSyncedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	return p, err
}

// CreatePipeline inserts a pipeline.
func (db *DB) CreatePipeline(ctx context.Context, p Pipeline) error {
	if p.SourceConfig == nil {
		p.SourceConfig = json.RawMessage(`{}`)
	}
	_, err := db.pool.Exec(ctx, `
INSERT INTO pipelines (id, name, source_kind, source_config, target_database, target_table, kafka_engine_table_name, mv_name, mode, is_paused, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		p.ID[:], p.Name, p.SourceKind, p.SourceConfig, p.TargetDatabase, p.TargetTable,
		p.KafkaEngineTableName, p.MVName, p.Mode, p.IsPaused, p.CreatedBy)
	return err
}

// PausePipeline toggles paused flag.
func (db *DB) PausePipeline(ctx context.Context, id ulid.ID, paused bool) error {
	_, err := db.pool.Exec(ctx, `UPDATE pipelines SET is_paused = $2, updated_at = now() WHERE id = $1`, id[:], paused)
	return err
}

// DeletePipeline removes a pipeline (cascades schema/drift/files).
func (db *DB) DeletePipeline(ctx context.Context, id ulid.ID) error {
	_, err := db.pool.Exec(ctx, `DELETE FROM pipelines WHERE id = $1`, id[:])
	return err
}

// ListActiveS3Pipelines returns non-paused S3 pipelines eligible for polling.
func (db *DB) ListActiveS3Pipelines(ctx context.Context) ([]Pipeline, error) {
	return db.ListPipelines(ctx, "s3")
}

// ListActiveKafkaPipelines returns Kafka pipelines eligible for drift sampling.
func (db *DB) ListActiveKafkaPipelines(ctx context.Context) ([]Pipeline, error) {
	return db.ListPipelines(ctx, "kafka")
}
