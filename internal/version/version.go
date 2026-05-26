// Package version exposes build-time version metadata injected via LDFLAGS.
//
// The Makefile passes -ldflags "-X github.com/suhrut/gvgw/internal/version.Version=..."
// at build time. In a `go run` or `go test` context the values stay as
// "unknown", which is the desired behavior.
package version

// These variables are set at build time via -ldflags. Keep them as
// package-level vars (not consts) so the linker can override them.
var (
	// Version is the semver / git-describe string.
	Version = "unknown"

	// Commit is the short git commit hash.
	Commit = "unknown"

	// Date is the build timestamp in RFC 3339 format (UTC).
	Date = "unknown"
)

// String returns a single-line summary suitable for `--version` output.
func String() string {
	return "version=" + Version + " commit=" + Commit + " built=" + Date
}
