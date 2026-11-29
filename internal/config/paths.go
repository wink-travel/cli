package config

import "path/filepath"

const fileName = "config.yaml"

// Path returns the config file of the platform goos, or "" when the environment names no place for
// it. macOS uses the same ~/.config as Linux.
func Path(goos string, getenv func(string) string) string {
	if dir := getenv("WINK_CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, fileName)
	}
	base := baseDir(goos, getenv)
	if base == "" {
		return ""
	}
	return filepath.Join(base, "wink", fileName)
}

func baseDir(goos string, getenv func(string) string) string {
	if goos == "windows" {
		return getenv("APPDATA")
	}
	// The XDG specification says to ignore a relative path.
	if dir := getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
		return dir
	}
	if home := getenv("HOME"); home != "" {
		return filepath.Join(home, ".config")
	}
	return ""
}
