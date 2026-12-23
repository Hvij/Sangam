package sources

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/Hvij/Sangam/internal/health"
)

var s3Type = Type{
	Kind: "s3", Label: "S3 bucket",
	Description: "Access, object count and how recently files arrived. Works with any S3-compatible store.",
	Fields: []Field{
		{Key: "endpoint", Label: "Endpoint", Type: "text", Required: true, Address: true, Default: "s3.amazonaws.com", Help: "Host and optional port, without https://."},
		{Key: "tls", Label: "Use TLS", Type: "checkbox", Default: "true", Address: true},
		{Key: "region", Label: "Region", Type: "text", Placeholder: "us-east-1", Help: "Leave empty to detect it."},
		{Key: "bucket", Label: "Bucket", Type: "text", Required: true},
		{Key: "prefix", Label: "Prefix", Type: "text", Placeholder: "events/", Help: "Watch only keys that start with this."},
		{Key: "access_key", Label: "Access key ID", Type: "text", Help: "Leave empty for a public bucket."},
		{Key: "secret_key", Label: "Secret access key", Type: "text", Secret: true},
		{Key: "max_age", Label: "Age limit (hours)", Type: "number", Help: "Warn when no new file arrived for this long. Three times this is critical. Leave empty to skip."},
	},
	Check: checkS3,
}

// scanLimit caps how many objects one check lists.
// shortcut: in larger prefixes the newest file may lie past the cap, so
// freshness is reported as unknown. Use a narrower prefix, or read bucket
// inventory if people need whole buckets.
const scanLimit = 50_000

func checkS3(ctx context.Context, cfg map[string]string) health.Report {
	hint := "Check the endpoint, bucket name and keys. The key needs s3:ListBucket on this bucket."
	opts := &minio.Options{Secure: cfg["tls"] == "true", Region: cfg["region"], MaxRetries: 2}
	if cfg["access_key"] != "" {
		opts.Creds = credentials.NewStaticV4(cfg["access_key"], cfg["secret_key"], "")
	}
	cl, err := minio.New(cfg["endpoint"], opts)
	if err != nil {
		return unreachable(err, hint)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	start := time.Now()
	var first time.Duration
	var count, bytes int64
	var newest minio.ObjectInfo
	for o := range cl.ListObjects(ctx, cfg["bucket"], minio.ListObjectsOptions{Prefix: cfg["prefix"], Recursive: true}) {
		if o.Err != nil {
			return unreachable(o.Err, hint)
		}
		if first == 0 {
			first = time.Since(start)
		}
		if strings.HasSuffix(o.Key, "/") {
			continue // a folder marker, not data
		}
		count++
		bytes += o.Size
		if o.LastModified.After(newest.LastModified) {
			newest = o
		}
		if count >= scanLimit {
			break
		}
	}
	if first == 0 {
		first = time.Since(start)
	}
	if ctx.Err() != nil {
		return unreachable(ctx.Err(), "Listing took over 30 seconds. Use a narrower prefix.")
	}
	capped := count >= scanLimit
	r := health.Report{Checks: []health.Check{{
		Key: "reachable", Title: "Bucket answers", State: health.OK, Detail: fmt.Sprintf("Answered in %d ms", first.Milliseconds()),
	}}}
	files := health.Check{Key: "files", Title: "Files", State: health.OK, Detail: fmt.Sprintf("%d files", count)}
	if capped {
		files.Detail = fmt.Sprintf("More than %d files", scanLimit)
	}
	if count == 0 {
		files.State, files.Detail = health.Warn, "No files under this prefix"
		files.Hint = "Check the prefix, and whether the job that writes here has run."
	}
	r.Checks = append(r.Checks, files)
	if limit := time.Duration(number(cfg["max_age"], 0)) * time.Hour; limit > 0 && count > 0 {
		age := time.Since(newest.LastModified)
		c := health.Check{Key: "freshness", Title: "New files arrive", State: health.OK, Detail: "Newest file arrived " + ago(age)}
		switch {
		case capped && age > limit:
			c.State, c.Detail = health.Skip, fmt.Sprintf("Not checked: over %d files. Use a narrower prefix.", scanLimit)
		case age > 3*limit:
			c.State = health.Crit
		case age > limit:
			c.State = health.Warn
		}
		if c.State == health.Warn || c.State == health.Crit {
			c.Hint = "Check the job that writes here. If this gap is normal, raise the age limit."
		}
		r.Checks = append(r.Checks, c)
	}
	if count > 0 {
		r.Tables = []health.Table{{
			Title: "Contents", Columns: []string{"Files", "Bytes", "Newest file", "Arrived"},
			Rows: [][]any{{count, bytes, newest.Key, newest.LastModified.UTC().Format(time.RFC3339)}},
		}}
	}
	return r
}
