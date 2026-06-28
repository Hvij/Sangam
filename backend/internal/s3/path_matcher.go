package s3

import (
	"fmt"
	"regexp"
	"strings"
)

// PathMatcher matches S3 keys against path patterns with {name} placeholders
// and * / ** wildcards, extracting hive-style partition values.
type PathMatcher struct {
	pattern string
	re      *regexp.Regexp
	names   []string
}

// NewPathMatcher compiles a path pattern such as
// events/year={year}/month={month}/day={day}/*.parquet.
func NewPathMatcher(pattern string) (*PathMatcher, error) {
	pattern = strings.TrimPrefix(strings.TrimSpace(pattern), "/")
	if pattern == "" {
		return nil, fmt.Errorf("empty path pattern")
	}
	re, names, err := compilePattern(pattern)
	if err != nil {
		return nil, err
	}
	return &PathMatcher{pattern: pattern, re: re, names: names}, nil
}

// Match reports whether key matches the pattern and returns extracted partitions.
func (m *PathMatcher) Match(key string) (bool, map[string]string) {
	key = strings.TrimPrefix(strings.TrimSpace(key), "/")
	if key == "" {
		return false, nil
	}
	sub := m.re.FindStringSubmatch(key)
	if sub == nil {
		return false, nil
	}
	out := make(map[string]string, len(m.names))
	for i, name := range m.names {
		out[name] = sub[i+1]
	}
	return true, out
}

// StaticPrefix returns the longest literal S3 prefix before the first wildcard
// or placeholder segment, for ListObjectsV2 prefix filtering.
func StaticPrefix(pattern string) string {
	pattern = strings.TrimPrefix(strings.TrimSpace(pattern), "/")
	if pattern == "" {
		return ""
	}
	parts := strings.Split(pattern, "/")
	var prefix []string
	for _, part := range parts {
		if part == "" {
			continue
		}
		if part == "**" || strings.Contains(part, "*") || strings.Contains(part, "{") {
			break
		}
		prefix = append(prefix, part)
	}
	return strings.Join(prefix, "/")
}

func compilePattern(pattern string) (*regexp.Regexp, []string, error) {
	parts := strings.Split(pattern, "/")
	var b strings.Builder
	b.WriteString("^")
	names := make([]string, 0, 4)
	for i, part := range parts {
		if part == "" {
			continue
		}
		if i > 0 {
			b.WriteString("/")
		}
		seg, segNames, err := compileSegment(part)
		if err != nil {
			return nil, nil, err
		}
		b.WriteString(seg)
		names = append(names, segNames...)
	}
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil, nil, err
	}
	return re, names, nil
}

func compileSegment(part string) (string, []string, error) {
	if part == "**" {
		return ".+", nil, nil
	}
	if !strings.Contains(part, "{") && !strings.Contains(part, "*") {
		return regexp.QuoteMeta(part), nil, nil
	}

	var b strings.Builder
	names := make([]string, 0, 2)
	rest := part
	for rest != "" {
		if strings.HasPrefix(rest, "**") {
			b.WriteString(".*")
			rest = rest[2:]
			continue
		}
		if strings.HasPrefix(rest, "*") {
			b.WriteString("[^/]*")
			rest = rest[1:]
			continue
		}
		if idx := strings.Index(rest, "{"); idx >= 0 {
			if idx > 0 {
				b.WriteString(regexp.QuoteMeta(rest[:idx]))
			}
			rest = rest[idx:]
			end := strings.Index(rest, "}")
			if end < 0 {
				return "", nil, fmt.Errorf("unclosed placeholder in %q", part)
			}
			name := rest[1:end]
			if name == "" {
				return "", nil, fmt.Errorf("empty placeholder in %q", part)
			}
			names = append(names, name)
			b.WriteString("(?P<")
			b.WriteString(name)
			b.WriteString(">[^/]+)")
			rest = rest[end+1:]
			continue
		}
		b.WriteString(regexp.QuoteMeta(rest))
		rest = ""
	}
	return b.String(), names, nil
}
