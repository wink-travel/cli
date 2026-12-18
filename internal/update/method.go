package update

import (
	"path/filepath"
	"runtime/debug"
	"strings"
)

const (
	homebrewUpgrade = "run: brew update && brew upgrade wink-cli (a new release can take a while to reach Homebrew)"
	goUpgrade       = "run: go install github.com/wink-travel/cli/cmd/wink@latest (a new release can take a while to reach the Go module proxy)"
	downloadUpgrade = "download it from https://github.com/wink-travel/cli/releases/latest"
)

// Upgrade says how to upgrade the wink at executable, whose build information is build.
func Upgrade(executable string, build *debug.BuildInfo) string {
	// Homebrew links bin/wink to the file in its Cellar.
	if resolved, err := filepath.EvalSymlinks(executable); err == nil {
		executable = resolved
	}
	switch {
	case strings.Contains(filepath.ToSlash(executable), "/Cellar/wink-cli/"):
		return homebrewUpgrade
	case build != nil && build.Main.Sum != "":
		// Go records the checksum of the main module only when it fetched that module, as
		// "go install module@version" does. Release archives are built from a checkout.
		return goUpgrade
	}
	return downloadUpgrade
}
