package version

import "testing"

func TestCurrentReturnsPackageVars(t *testing.T) {
	t.Parallel()

	// We deliberately do NOT assert specific values — those are stamped at
	// link time and the package-level defaults ("dev"/"unknown") are the
	// legitimate fallback for un-stamped binaries (e.g. `go test`, `go run`).
	//
	// What we DO want to lock down:
	//   1. Current() returns the package-level vars verbatim.
	//   2. All three fields are non-empty by default (no zero-value slipping
	//      past a future refactor).
	//
	// Testing the linker's -X override is intentionally out of scope here —
	// that belongs in an end-to-end build smoke test, not a unit test.

	got := Current()

	if got.Version == "" {
		t.Error("Version: want non-empty default, got empty string")
	}
	if got.BuildSHA == "" {
		t.Error("BuildSHA: want non-empty default, got empty string")
	}
	if got.BuildDate == "" {
		t.Error("BuildDate: want non-empty default, got empty string")
	}

	if got.Version != Version {
		t.Errorf("Version: want %q, got %q", Version, got.Version)
	}
	if got.BuildSHA != BuildSHA {
		t.Errorf("BuildSHA: want %q, got %q", BuildSHA, got.BuildSHA)
	}
	if got.BuildDate != BuildDate {
		t.Errorf("BuildDate: want %q, got %q", BuildDate, got.BuildDate)
	}
}
