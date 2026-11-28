// Package version reports which build of wink is running.
package version

import (
	"fmt"
	"runtime/debug"
	"strings"
)

const (
	devVersion   = "dev"
	unknownValue = "unknown"
)

// Stamped at build time with -ldflags "-X <module>/internal/version.<name>=<value>".
var version, commit, date string

// Info identifies a build.
type Info struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}

// String is the line printed by "wink version" and "wink --version".
func (i Info) String() string {
	return fmt.Sprintf("wink %s (commit %s, built %s)", i.Version, i.Commit, i.Date)
}

// Get returns the stamped values, falling back to what the Go toolchain recorded.
func Get() Info {
	build, _ := debug.ReadBuildInfo()
	return resolve(Info{Version: version, Commit: commit, Date: date}, build)
}

func resolve(stamped Info, build *debug.BuildInfo) Info {
	recorded := fromBuild(build)
	return Info{
		Version: firstNonEmpty(stamped.Version, recorded.Version, devVersion),
		Commit:  firstNonEmpty(stamped.Commit, recorded.Commit, unknownValue),
		Date:    firstNonEmpty(stamped.Date, recorded.Date, unknownValue),
	}
}

// fromBuild covers "go install module@ref" (module version) and local builds (VCS settings).
func fromBuild(build *debug.BuildInfo) Info {
	if build == nil {
		return Info{}
	}
	settings := make(map[string]string, len(build.Settings))
	for _, s := range build.Settings {
		settings[s.Key] = s.Value
	}
	info := Info{Commit: settings["vcs.revision"], Date: settings["vcs.time"]}
	if info.Commit != "" && settings["vcs.modified"] == "true" {
		info.Commit += "-dirty"
	}
	if v := build.Main.Version; v != "(devel)" {
		info.Version = strings.TrimPrefix(v, "v")
	}
	return info
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
