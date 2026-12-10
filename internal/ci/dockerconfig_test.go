package ci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A background agent may not use the macOS keychain, where Docker keeps logins by default. The deployment
// therefore gives Docker a config of its own that already names the registry, so no keychain helper is chosen,
// and keeps the agent's context, plugins and builders.
func TestDeploymentLogsInWithoutTheKeychain(t *testing.T) {
	_, after, found := strings.Cut(specs(t), "# >>> docker config")
	block, rest, closed := strings.Cut(after, "# <<< docker config")
	if !found || !closed {
		t.Fatal("the deployment sets no docker config")
	}
	if !strings.Contains(rest, "bash ./push-image.sh .") {
		t.Fatal("the docker config must be set before the image is pushed")
	}
	lines := strings.Split(block, "\n")[1:]
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}

	home, bin, copied := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "config.json")
	for _, dir := range []string{"cli-plugins", "contexts"} {
		if err := os.MkdirAll(filepath.Join(home, ".docker", dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	docker := "#!/usr/bin/env bash\necho desktop-linux\n"
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(docker), 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	script := "set -euo pipefail\n" + strings.Join(lines, "\n") +
		"\ncp \"$DOCKER_CONFIG/config.json\" \"$COPY\"\necho \"dir=$DOCKER_CONFIG\"\n" +
		"test -L \"$DOCKER_CONFIG/cli-plugins\" && test -L \"$DOCKER_CONFIG/contexts\"\necho \"buildx=$BUILDX_CONFIG\"\n"
	out, err := command(repoPath(t), []string{"HOME=" + home, "COPY=" + copied, "PATH=" + bin + ":" + os.Getenv("PATH")}, "bash", "-c", script)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	config, err := os.ReadFile(copied) //nolint:gosec // a temp file
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"auths":{"ghcr.io":{}},"currentContext":"desktop-linux"}`; string(config) != want {
		t.Errorf("config = %s, want %s", config, want)
	}
	if !strings.Contains(out, "buildx="+filepath.Join(home, ".docker", "buildx")) {
		t.Errorf("the agent's builders are lost:\n%s", out)
	}
	_, dir, _ := strings.Cut(out, "dir=")
	dir, _, _ = strings.Cut(dir, "\n")
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the config, which holds the login, was left behind: %s", dir)
	}
}
