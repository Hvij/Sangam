package ch

import (
	"testing"

	"github.com/ClickHouse/clickhouse-go/v2"
)

func TestProtocolForPort(t *testing.T) {
	cases := map[int]clickhouse.Protocol{
		8123: clickhouse.HTTP,   // HTTP interface (plaintext)
		8443: clickhouse.HTTP,   // HTTPS interface (pair with secure=true)
		9000: clickhouse.Native, // native (plaintext)
		9440: clickhouse.Native, // native + TLS
		9001: clickhouse.Native, // anything else defaults to native
	}
	for port, want := range cases {
		if got := protocolForPort(port); got != want {
			t.Errorf("protocolForPort(%d) = %v, want %v", port, got, want)
		}
	}
}
