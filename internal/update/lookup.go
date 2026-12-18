package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wink-travel/cli/internal/fsutil"
	"github.com/wink-travel/cli/internal/procgroup"
)

const (
	// Argument makes wink look up the latest release and do nothing else. It is not a command: only
	// wink starts itself with it.
	Argument = "__look-up-release"

	// LatestURL answers with the latest release, without drafts and pre-releases.
	LatestURL = "https://api.github.com/repos/wink-travel/cli/releases/latest"

	lookupLimit = 5 * time.Second
	answerLimit = 1 << 20
)

// Start runs executable with Argument in the background and returns at once. The lookup outlives
// this process, has none of its streams, and gets none of wink's variables but the directory of the
// config file, so no credential reaches it.
func Start(executable, configDir string) error {
	configDir, err := filepath.Abs(configDir)
	if err != nil {
		return err
	}
	command := exec.CommandContext(context.Background(), executable, Argument) //nolint:gosec // wink itself
	command.Env = append(withoutWink(os.Environ()), "WINK_CONFIG_DIR="+configDir)
	// Not the directory the user is in, which they may want to remove.
	command.Dir = configDir
	procgroup.Detach(command)
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

// withoutWink leaves out the variables of wink. Windows ignores the case of their names.
func withoutWink(environ []string) []string {
	kept := make([]string, 0, len(environ))
	for _, variable := range environ {
		if !strings.HasPrefix(strings.ToUpper(variable), "WINK_") {
			kept = append(kept, variable)
		}
	}
	return kept
}

// LookUp asks url for the latest release and keeps its version in dir for the commands that follow.
// The request says nothing about the user or the installed version.
func LookUp(ctx context.Context, url, dir string) error {
	err := lookUp(ctx, url, dir)
	if err != nil {
		RecordFailure(dir, time.Now())
	}
	return err
}

func lookUp(ctx context.Context, url, dir string) error {
	ctx, cancel := context.WithTimeout(ctx, lookupLimit)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "wink-cli")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("the release lookup was answered with %s", response.Status)
	}
	var answer struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, answerLimit)).Decode(&answer); err != nil {
		return err
	}
	version := strings.TrimPrefix(answer.TagName, "v")
	if !releaseVersion.MatchString(version) {
		return fmt.Errorf("the latest release has the tag %q, which is not a version", answer.TagName)
	}
	return keep(dir, version)
}

// keep replaces the version of the last lookup, which a command may be reading.
func keep(dir, version string) error {
	content, err := json.Marshal(release{Version: version})
	if err != nil {
		return err
	}
	return fsutil.ReplaceFile(filepath.Join(dir, releaseFile), append(content, '\n'))
}
