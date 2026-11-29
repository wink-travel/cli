package credential

import (
	"path/filepath"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

const directory = "credentials"

// Dir returns where the platform goos keeps logins, or "" when the environment names no place. It is
// beside the config file, except that on Windows it stays on the machine, as the keychain does.
func Dir(goos string, getenv func(string) string) string {
	if goos == "windows" && getenv("WINK_CONFIG_DIR") == "" {
		local := getenv("LOCALAPPDATA")
		if local == "" {
			return ""
		}
		return filepath.Join(local, "wink", directory)
	}
	path := config.Path(goos, getenv)
	if path == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(path), directory)
}

// Insecure reports whether WINK_INSECURE_STORAGE asks for logins in a plain file.
func Insecure(getenv func(string) string) (bool, error) {
	switch value := getenv("WINK_INSECURE_STORAGE"); value {
	case "1", "true":
		return true, nil
	case "", "0", "false":
		return false, nil
	default:
		return false, clierr.Usagef("WINK_INSECURE_STORAGE: invalid value %q: use 1 or 0", value)
	}
}
