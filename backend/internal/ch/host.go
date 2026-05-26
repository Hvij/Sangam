package ch

import (
	"os"
	"strings"
)

// NormalizeHost rewrites loopback hosts when SANGAM_DOCKER_HOST_ALIAS is set (Docker Desktop / Linux host-gateway).
func NormalizeHost(host string) string {
	alias := strings.TrimSpace(os.Getenv("SANGAM_DOCKER_HOST_ALIAS"))
	if alias == "" {
		return strings.TrimSpace(host)
	}
	h := strings.TrimSpace(strings.ToLower(host))
	switch h {
	case "localhost", "127.0.0.1", "::1":
		return alias
	default:
		return strings.TrimSpace(host)
	}
}
