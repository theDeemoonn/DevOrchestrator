package version

import (
	"fmt"
	"runtime"
)

// These variables are populated at link time via -ldflags.
var (
	Version = "1.0.0-dev"
	Commit  = "none"
	Date    = "unknown"
)

// Info describes the build metadata for DevOrchestrator.
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	Date      string `json:"date"`
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
}

// Current returns the build metadata for the running binary.
func Current() Info {
	return Info{
		Version:   Version,
		Commit:    Commit,
		Date:      Date,
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
	}
}

// String formats build metadata as a concise human-readable line.
func (i Info) String() string {
	return fmt.Sprintf("devorchestrator %s (commit: %s, built: %s, %s, %s/%s)",
		i.Version, i.Commit, i.Date, i.GoVersion, i.OS, i.Arch)
}
