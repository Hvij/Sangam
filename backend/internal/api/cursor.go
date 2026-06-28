package api

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func parseListLimit(r *http.Request) int {
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	return limit
}

func encodeDLQCursor(t time.Time, offset uint64) string {
	raw := t.UTC().Format(time.RFC3339Nano) + "|" + strconv.FormatUint(offset, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeDLQCursor(cursor string) (*time.Time, *uint64, error) {
	if cursor == "" {
		return nil, nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, nil, err
	}
	parts := strings.SplitN(string(b), "|", 2)
	if len(parts) != 2 {
		return nil, nil, err
	}
	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return nil, nil, err
	}
	off, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return nil, nil, err
	}
	return &t, &off, nil
}
