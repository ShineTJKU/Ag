// Package buildinfo carries build identity injected at link time via
// -ldflags. Runtime V1: every binary exposes git_commit / version / build_time
// through /runtime/info and startup logs so a running process can always be
// traced back to the exact source commit (CODE->IMAGE->RUNTIME identity).
package buildinfo

var (
	// Version is the project version (e.g. v1.0.0).
	Version = "dev"
	// GitCommit is the short git commit hash the binary was built from.
	GitCommit = "unknown"
	// BuildTime is the UTC build timestamp.
	BuildTime = "unknown"
	// ImageID is the OCI image identity (image name@digest) when running in a
	// container; empty for host binaries.
	ImageID = ""
)

// Identity returns the build identity as a flat map for /runtime/info.
func Identity() map[string]string {
	return map[string]string{
		"version":    Version,
		"git_commit": GitCommit,
		"build_time": BuildTime,
		"image_id":   ImageID,
	}
}
