package s3

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ObjectMeta is one S3 object returned by listing.
type ObjectMeta struct {
	Key          string
	ETag         string
	LastModified time.Time
	SizeBytes    int64
}

// ListInput configures S3 object listing for a pipeline path pattern.
type ListInput struct {
	Path            string
	AccessKeyID     string
	SecretAccessKey string
	Endpoint        string
	Region          string
	MaxKeys         int32
}

// ParsedPath holds bucket/region/prefix extracted from an S3 URL or pattern.
type ParsedPath struct {
	Bucket   string
	Region   string
	KeyPat   string // pattern relative to bucket root
	BaseURL  string // scheme + host for rebuilding per-file URLs
	Style    string // "virtual" | "path"
}

// ParsePath extracts bucket, region, and key pattern from common S3 URL forms.
func ParsePath(raw string) (ParsedPath, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ParsedPath{}, fmt.Errorf("empty path")
	}
	if strings.HasPrefix(raw, "s3://") {
		return parseS3URI(raw)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ParsedPath{}, fmt.Errorf("parse path: %w", err)
	}
	host := strings.ToLower(u.Host)
	key := strings.TrimPrefix(u.Path, "/")

	// bucket.s3.region.amazonaws.com/key
	if strings.Contains(host, ".s3.") && strings.HasSuffix(host, ".amazonaws.com") {
		bucket := strings.Split(host, ".s3.")[0]
		region := extractVirtualHostRegion(host)
		return ParsedPath{
			Bucket:  bucket,
			Region:  region,
			KeyPat:  key,
			BaseURL: fmt.Sprintf("%s://%s", u.Scheme, u.Host),
			Style:   "virtual",
		}, nil
	}
	// bucket.s3.amazonaws.com/key
	if strings.HasSuffix(host, ".s3.amazonaws.com") {
		bucket := strings.TrimSuffix(host, ".s3.amazonaws.com")
		return ParsedPath{
			Bucket:  bucket,
			Region:  "us-east-1",
			KeyPat:  key,
			BaseURL: fmt.Sprintf("%s://%s", u.Scheme, u.Host),
			Style:   "virtual",
		}, nil
	}
	// s3.region.amazonaws.com/bucket/key
	if strings.HasPrefix(host, "s3.") && strings.HasSuffix(host, ".amazonaws.com") {
		region := strings.TrimSuffix(strings.TrimPrefix(host, "s3."), ".amazonaws.com")
		parts := strings.SplitN(key, "/", 2)
		if len(parts) < 1 || parts[0] == "" {
			return ParsedPath{}, fmt.Errorf("path-style URL missing bucket")
		}
		k := ""
		if len(parts) == 2 {
			k = parts[1]
		}
		return ParsedPath{
			Bucket:  parts[0],
			Region:  region,
			KeyPat:  k,
			BaseURL: fmt.Sprintf("%s://%s/%s", u.Scheme, u.Host, parts[0]),
			Style:   "path",
		}, nil
	}
	// Custom endpoint: https://minio:9000/bucket/key
	if key != "" {
		parts := strings.SplitN(key, "/", 2)
		if len(parts) >= 1 && parts[0] != "" {
			k := ""
			if len(parts) == 2 {
				k = parts[1]
			}
			return ParsedPath{
				Bucket:  parts[0],
				Region:  "us-east-1",
				KeyPat:  k,
				BaseURL: fmt.Sprintf("%s://%s/%s", u.Scheme, u.Host, parts[0]),
				Style:   "path",
			}, nil
		}
	}
	return ParsedPath{}, fmt.Errorf("unsupported S3 path: %s", raw)
}

func parseS3URI(raw string) (ParsedPath, error) {
	rest := strings.TrimPrefix(raw, "s3://")
	parts := strings.SplitN(rest, "/", 2)
	if parts[0] == "" {
		return ParsedPath{}, fmt.Errorf("s3 URI missing bucket")
	}
	key := ""
	if len(parts) == 2 {
		key = parts[1]
	}
	return ParsedPath{
		Bucket:  parts[0],
		Region:  "us-east-1",
		KeyPat:  key,
		BaseURL: "s3://" + parts[0],
		Style:   "path",
	}, nil
}

func extractVirtualHostRegion(host string) string {
	// bucket.s3.region.amazonaws.com
	parts := strings.Split(host, ".")
	for i, p := range parts {
		if p == "s3" && i+1 < len(parts) && parts[i+1] != "amazonaws" {
			return parts[i+1]
		}
	}
	return "us-east-1"
}

// FileURL rebuilds a concrete object URL from the parsed base and object key.
func FileURL(parsed ParsedPath, key string) string {
	key = strings.TrimPrefix(key, "/")
	switch {
	case strings.HasPrefix(parsed.BaseURL, "s3://"):
		return parsed.BaseURL + "/" + key
	case parsed.Style == "virtual":
		return parsed.BaseURL + "/" + key
	default:
		return parsed.BaseURL + "/" + key
	}
}

// ListObjects lists S3 keys matching pattern under the configured path.
func ListObjects(ctx context.Context, in ListInput) ([]ObjectMeta, error) {
	parsed, err := ParsePath(in.Path)
	if err != nil {
		return nil, err
	}
	matcher, err := NewPathMatcher(parsed.KeyPat)
	if err != nil {
		return nil, err
	}
	prefix := StaticPrefix(parsed.KeyPat)

	region := in.Region
	if region == "" {
		region = parsed.Region
	}
	cfg, err := loadAWSConfig(ctx, region, in.Endpoint, in.AccessKeyID, in.SecretAccessKey)
	if err != nil {
		return nil, err
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if in.Endpoint != "" {
			o.BaseEndpoint = aws.String(strings.TrimRight(in.Endpoint, "/"))
			o.UsePathStyle = true
		}
	})

	maxKeys := in.MaxKeys
	if maxKeys <= 0 {
		maxKeys = 1000
	}

	var out []ObjectMeta
	paginator := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{
		Bucket:  aws.String(parsed.Bucket),
		Prefix:  aws.String(prefix),
		MaxKeys: aws.Int32(maxKeys),
	})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("list objects: %w", err)
		}
		for _, obj := range page.Contents {
			if obj.Key == nil {
				continue
			}
			key := *obj.Key
			if ok, _ := matcher.Match(key); !ok {
				continue
			}
			etag := strings.Trim(aws.ToString(obj.ETag), `"`)
			var mod time.Time
			if obj.LastModified != nil {
				mod = *obj.LastModified
			}
			out = append(out, ObjectMeta{
				Key:          key,
				ETag:         etag,
				LastModified: mod,
				SizeBytes:    aws.ToInt64(obj.Size),
			})
		}
	}
	return out, nil
}

func loadAWSConfig(ctx context.Context, region, endpoint, ak, sk string) (aws.Config, error) {
	opts := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}
	if ak != "" && sk != "" {
		opts = append(opts, config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(ak, sk, "")))
	}
	if endpoint != "" {
		opts = append(opts, config.WithBaseEndpoint(strings.TrimRight(endpoint, "/")))
	}
	return config.LoadDefaultConfig(ctx, opts...)
}
