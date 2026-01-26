package cmd

// Version information set at build time via ldflags
var (
	// Version is the semantic version (set via ldflags)
	Version = "dev"

	// Commit is the git commit hash (set via ldflags)
	Commit = "unknown"

	// BuildDate is the build timestamp (set via ldflags)
	BuildDate = "unknown"
)

// FullVersion returns a formatted version string
func FullVersion() string {
	return Version + " (" + Commit + ")"
}
