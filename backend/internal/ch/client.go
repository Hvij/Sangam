package ch

import (
	"context"
	"crypto/tls"
	"fmt"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// ClusterConfig holds connection parameters.
type ClusterConfig struct {
	Host     string
	Port     int
	Database string
	Username string
	Password string
	Secure   bool
}

// Client wraps ClickHouse connections.
type Client struct {
	userConn   driver.Conn
	systemConn driver.Conn
	cfg        ClusterConfig
}

// TableRow is a row from system.tables listing.
type TableRow struct {
	Database    string
	Name        string
	Engine      string
	TotalRows   uint64
	TotalBytes  uint64
	MetadataMod time.Time
}

// TableDetail is detailed table metadata.
type TableDetail struct {
	Database    string
	Name        string
	Engine      string
	TotalRows   uint64
	TotalBytes  uint64
	OrderBy     string
	PartitionBy string
	PrimaryKey  string
	TTL         string
	CreateQuery string
}

// ColumnRow is a column definition.
type ColumnRow struct {
	Name     string
	Type     string
	Default  string
	Comment  string
	Nullable bool
}

// ViewRefreshRow is one row from system.view_refreshes (refreshable materialized views).
type ViewRefreshRow struct {
	Database              string
	View                  string
	Status                string
	LastSuccessTime       *time.Time
	LastSuccessDurationMs *uint64
	LastRefreshTime       *time.Time
	LastRefreshReplica    string
	NextRefreshTime       *time.Time
	Exception             string
	Retry                 uint64
	Progress              *float64
	ReadRows              *uint64
	ReadBytes             *uint64
	TotalRows             *uint64
	WrittenRows           *uint64
	WrittenBytes          *uint64
}

// MVRow is a row from system.tables filtered to MaterializedView engine, augmented
// with the view's AS SELECT body parsed from create_table_query when possible.
type MVRow struct {
	Database    string
	Name        string
	Engine      string
	TargetTable string // resolved "TO <db>.<tbl>" target, empty when implicit (.inner table)
	TotalRows   uint64
	TotalBytes  uint64
	CreateQuery string
	AsSelect    string // best-effort extraction of the SELECT after "AS"
}

// InferredColumn is one column produced by DESCRIBE on a query/table function.
type InferredColumn struct {
	Name        string
	Type        string
	DefaultKind string
	DefaultExpr string
	Comment     string
}

// NewClient creates dual pools for user and system queries.
func NewClient(ctx context.Context, cfg ClusterConfig) (*Client, error) {
	userConn, err := openConn(ctx, cfg, "user")
	if err != nil {
		return nil, fmt.Errorf("user pool: %w", err)
	}
	systemConn, err := openConn(ctx, cfg, "system")
	if err != nil {
		userConn.Close()
		return nil, fmt.Errorf("system pool: %w", err)
	}
	return &Client{userConn: userConn, systemConn: systemConn, cfg: cfg}, nil
}

func openConn(ctx context.Context, cfg ClusterConfig, pool string) (driver.Conn, error) {
	host := NormalizeHost(cfg.Host)
	opts := &clickhouse.Options{
		Addr:     []string{fmt.Sprintf("%s:%d", host, cfg.Port)},
		Protocol: protocolForPort(cfg.Port),
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},
		DialTimeout:  15 * time.Second,
		MaxOpenConns: 10,
		MaxIdleConns: 5,
		Settings: clickhouse.Settings{
			"max_execution_time": 30,
		},
	}
	if cfg.Secure {
		opts.TLS = &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: host,
		}
	}
	conn, err := clickhouse.Open(opts)
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(ctx); err != nil {
		conn.Close()
		return nil, err
	}
	_ = pool
	return conn, nil
}

// protocolForPort selects the ClickHouse wire protocol from the port. The HTTP interface
// (8123 plaintext, 8443 TLS) is common in managed/Cloud and reverse-proxied setups; the
// native protocol (9000 plaintext, 9440 TLS) is the default everywhere else. Pair 8443/9440
// with the "secure" toggle for TLS.
func protocolForPort(port int) clickhouse.Protocol {
	switch port {
	case 8123, 8443:
		return clickhouse.HTTP
	default:
		return clickhouse.Native
	}
}

// Close closes both connections.
func (c *Client) Close() error {
	var err1, err2 error
	if c.userConn != nil {
		err1 = c.userConn.Close()
	}
	if c.systemConn != nil {
		err2 = c.systemConn.Close()
	}
	if err1 != nil {
		return err1
	}
	return err2
}

// Ping checks connectivity and returns server version.
func (c *Client) Ping(ctx context.Context) (string, error) {
	var version string
	err := c.systemConn.QueryRow(chCtx(ctx, "ping"), "SELECT version()").Scan(&version)
	return version, err
}

// ListTables returns tables from system.tables.
func (c *Client) ListTables(ctx context.Context, includeSystem bool) ([]TableRow, error) {
	q := `
SELECT database, name, engine, total_rows, total_bytes, metadata_modification_time
FROM system.tables
WHERE database NOT IN ('system', 'INFORMATION_SCHEMA', 'information_schema')
`
	if includeSystem {
		q = `
SELECT database, name, engine, total_rows, total_bytes, metadata_modification_time
FROM system.tables
WHERE 1=1
`
	}
	rows, err := c.systemConn.Query(chCtx(ctx, "list-tables"), q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TableRow
	for rows.Next() {
		var r TableRow
		if err := rows.Scan(&r.Database, &r.Name, &r.Engine, &r.TotalRows, &r.TotalBytes, &r.MetadataMod); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetTable returns table metadata.
func (c *Client) GetTable(ctx context.Context, database, table string) (TableDetail, error) {
	q := `
SELECT database, name, engine, total_rows, total_bytes,
       sorting_key, partition_key, primary_key, create_table_query
FROM system.tables
WHERE database = ? AND name = ?
`
	var d TableDetail
	var sortingKey, partitionKey, primaryKey string
	err := c.systemConn.QueryRow(chCtx(ctx, "get-table"), q, database, table).Scan(
		&d.Database, &d.Name, &d.Engine, &d.TotalRows, &d.TotalBytes,
		&sortingKey, &partitionKey, &primaryKey, &d.CreateQuery,
	)
	if err != nil {
		return TableDetail{}, err
	}
	d.OrderBy = sortingKey
	d.PartitionBy = partitionKey
	d.PrimaryKey = primaryKey
	// TTL from create query is complex; leave empty for M1 lite
	return d, nil
}

// ListColumns returns columns for a table.
func (c *Client) ListColumns(ctx context.Context, database, table string) ([]ColumnRow, error) {
	q := `
SELECT name, type, default_expression, comment,
       type LIKE 'Nullable(%)' AS nullable
FROM system.columns
WHERE database = ? AND table = ?
ORDER BY position
`
	rows, err := c.systemConn.Query(chCtx(ctx, "list-columns"), q, database, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ColumnRow
	for rows.Next() {
		var r ColumnRow
		var nullable uint8
		if err := rows.Scan(&r.Name, &r.Type, &r.Default, &r.Comment, &nullable); err != nil {
			return nil, err
		}
		r.Nullable = nullable == 1
		out = append(out, r)
	}
	return out, rows.Err()
}

func chCtx(ctx context.Context, suffix string) context.Context {
	// Append a unique run-id so concurrent introspection queries don't collide on
	// query_id — ClickHouse rejects duplicate concurrent ids with code 216 ("Query
	// with id ... is already running"). The "sangam:api:<suffix>" prefix keeps them
	// attributable in system.query_log (CLAUDE.md §5.6).
	return clickhouse.Context(ctx, clickhouse.WithQueryID(fmt.Sprintf("sangam:api:%s:%s", suffix, ulid.New().String())))
}

// Exec runs a statement on the user pool with a Sangam-prefixed query id of the form
// "sangam:<resourceType>:<resourceID>".
func (c *Client) Exec(ctx context.Context, query, resourceType, resourceID string) error {
	id := fmt.Sprintf("sangam:%s:%s", resourceType, resourceID)
	cctx := clickhouse.Context(ctx, clickhouse.WithQueryID(id))
	return c.userConn.Exec(cctx, query)
}

// ListMaterializedViews returns all MVs not in system databases.
func (c *Client) ListMaterializedViews(ctx context.Context) ([]MVRow, error) {
	q := `
SELECT database, name, engine, total_rows, total_bytes, create_table_query, as_select
FROM system.tables
WHERE engine = 'MaterializedView'
  AND database NOT IN ('system', 'INFORMATION_SCHEMA', 'information_schema')
ORDER BY database, name`
	rows, err := c.systemConn.Query(chCtx(ctx, "list-mvs"), q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MVRow
	for rows.Next() {
		var r MVRow
		if err := rows.Scan(&r.Database, &r.Name, &r.Engine, &r.TotalRows, &r.TotalBytes, &r.CreateQuery, &r.AsSelect); err != nil {
			return nil, err
		}
		r.TargetTable = extractTOTarget(r.CreateQuery)
		if r.AsSelect == "" {
			r.AsSelect = extractAsSelect(r.CreateQuery)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListViewRefreshes returns refresh status for all refreshable materialized views.
// Returns an empty slice when system.view_refreshes is unavailable (older ClickHouse).
func (c *Client) ListViewRefreshes(ctx context.Context) ([]ViewRefreshRow, error) {
	q := `
SELECT
  database,
  view,
  status,
  last_success_time,
  last_success_duration_ms,
  last_refresh_time,
  last_refresh_replica,
  next_refresh_time,
  exception,
  retry,
  progress,
  read_rows,
  read_bytes,
  total_rows,
  written_rows,
  written_bytes
FROM system.view_refreshes
WHERE database NOT IN ('system', 'INFORMATION_SCHEMA', 'information_schema')
ORDER BY database, view`
	rows, err := c.systemConn.Query(chCtx(ctx, "list-view-refreshes"), q)
	if err != nil {
		if strings.Contains(err.Error(), "view_refreshes") {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()
	var out []ViewRefreshRow
	for rows.Next() {
		var r ViewRefreshRow
		if err := rows.Scan(
			&r.Database, &r.View, &r.Status,
			&r.LastSuccessTime, &r.LastSuccessDurationMs,
			&r.LastRefreshTime, &r.LastRefreshReplica, &r.NextRefreshTime,
			&r.Exception, &r.Retry, &r.Progress,
			&r.ReadRows, &r.ReadBytes, &r.TotalRows,
			&r.WrittenRows, &r.WrittenBytes,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// QuerySystem runs a read query on the system connection pool.
func (c *Client) QuerySystem(ctx context.Context, suffix, query string, args ...any) (driver.Rows, error) {
	if c == nil || c.systemConn == nil {
		return nil, fmt.Errorf("clickhouse client not available")
	}
	return c.systemConn.Query(chCtx(ctx, suffix), query, args...)
}

// TableRowCount returns the row count from system.tables for one table.
func (c *Client) TableRowCount(ctx context.Context, database, table string) (int64, error) {
	var n int64
	err := c.systemConn.QueryRow(chCtx(ctx, "row-count"), `
SELECT toInt64(total_rows) FROM system.tables WHERE database = ? AND name = ?`, database, table).Scan(&n)
	if err != nil {
		return 0, err
	}
	return n, nil
}

// DescribeQuery returns the inferred column list for an arbitrary SELECT or table function.
// Useful for sampling Kafka topics or S3 paths via "DESCRIBE TABLE <expr>".
func (c *Client) DescribeQuery(ctx context.Context, expr string) ([]InferredColumn, error) {
	q := "DESCRIBE TABLE (" + expr + ")"
	rows, err := c.systemConn.Query(chCtx(ctx, "describe"), q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []InferredColumn
	for rows.Next() {
		var ic InferredColumn
		// DESCRIBE returns: name, type, default_type, default_expression, comment, codec_expression, ttl_expression
		var codec, ttl string
		if err := rows.Scan(&ic.Name, &ic.Type, &ic.DefaultKind, &ic.DefaultExpr, &ic.Comment, &codec, &ttl); err != nil {
			return nil, err
		}
		out = append(out, ic)
	}
	return out, rows.Err()
}

// PreviewSelect runs an arbitrary SELECT and returns up to `limit` rows as
// JSON-serializable maps. Caller is responsible for guarding the SQL (e.g.,
// must be a SELECT or table-function preview).
func (c *Client) PreviewSelect(ctx context.Context, query string, limit int) ([]map[string]any, error) {
	if limit <= 0 {
		limit = 20
	}
	q := fmt.Sprintf("%s LIMIT %d", query, limit)
	rows, err := c.userConn.Query(chCtx(ctx, "preview"), q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols := rows.Columns()
	out := make([]map[string]any, 0, limit)
	for rows.Next() {
		dest := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range dest {
			ptrs[i] = &dest[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(cols))
		for i, c := range cols {
			row[c] = dest[i]
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// InsertRows batch-inserts rows into a table using the native protocol.
func (c *Client) InsertRows(ctx context.Context, database, table string, columns []string, rows [][]any, resourceType, resourceID string) (int, error) {
	if c == nil || c.userConn == nil || len(rows) == 0 {
		return 0, nil
	}
	colList := strings.Join(columns, ", ")
	q := fmt.Sprintf("INSERT INTO `%s`.`%s` (%s)", escapeCHIdent(database), escapeCHIdent(table), colList)
	id := fmt.Sprintf("sangam:%s:%s", resourceType, resourceID)
	cctx := clickhouse.Context(ctx, clickhouse.WithQueryID(id))
	batch, err := c.userConn.PrepareBatch(cctx, q)
	if err != nil {
		return 0, err
	}
	for _, row := range rows {
		if err := batch.Append(row...); err != nil {
			return 0, err
		}
	}
	if err := batch.Send(); err != nil {
		return 0, err
	}
	return len(rows), nil
}

func escapeCHIdent(s string) string {
	return strings.ReplaceAll(s, "`", "``")
}

// extractTOTarget parses "TO db.table" from the CREATE MATERIALIZED VIEW statement.
// Returns "" when the view uses an implicit .inner target.
func extractTOTarget(createQuery string) string {
	const marker = " TO "
	upper := strings.ToUpper(createQuery)
	idx := strings.Index(upper, marker)
	if idx < 0 {
		return ""
	}
	rest := strings.TrimSpace(createQuery[idx+len(marker):])
	end := strings.IndexAny(rest, " (\n\r\t")
	if end < 0 {
		end = len(rest)
	}
	return strings.Trim(rest[:end], "`")
}

// extractAsSelect parses the SELECT body after "AS" from a CREATE statement.
func extractAsSelect(createQuery string) string {
	upper := strings.ToUpper(createQuery)
	idx := strings.LastIndex(upper, " AS ")
	if idx < 0 {
		return ""
	}
	return strings.TrimSpace(createQuery[idx+4:])
}
