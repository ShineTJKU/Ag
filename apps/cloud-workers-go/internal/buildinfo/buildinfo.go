// Package buildinfo carries worker build identity injected at link time via
// -ldflags (RUNTIME-CONFIG-01 §7/§44): every worker image can report which
// git commit it was built from.
package buildinfo

var (
	Version   = "dev"
	GitCommit = "unknown"
	BuildTime = "unknown"
)
