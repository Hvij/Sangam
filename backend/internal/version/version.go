// Package version exposes build-time metadata stamped via -ldflags.
//
// All three identifiers are intentionally var (not const) so that the linker
// can replace them at build time:
//
//	go build -ldflags "-X github.com/sangam/sangam/backend/internal/version.Version=v1.0.0 \
//	                   -X github.com/sangam/sangam/backend/internal/version.BuildSHA=abc1234 \
//	                   -X github.com/sangam/sangam/backend/internal/version.BuildDate=2026-05-26T14:30:00Z"
package version

// Default values are deliberately the string "dev" / "unknown" so an
// un-stamped binary (e.g. `go run`) is obviously not a release build.
var (
	// Version is the semantic version of this build (e.g. "v1.0.0").
	Version = "dev"
	// BuildSHA is the short git SHA of the commit this binary was built from.
	BuildSHA = "unknown"
	// BuildDate is the RFC 3339 UTC timestamp of the build.
	BuildDate = "unknown"
)

// Info is a convenience aggregate used by /api/v1/settings/system and by the
// "sangam_build_info" Prometheus gauge labels.
type Info struct {
	Version   string `json:"version"`
	BuildSHA  string `json:"build_sha"`
	BuildDate string `json:"build_date"`
}

// Current returns the build's stamped identifiers.
func Current() Info {
	return Info{Version: Version, BuildSHA: BuildSHA, BuildDate: BuildDate}
}
