package ci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A background agent may not use the macOS keychain, where Docker keeps logins by default. The deployment
// therefore gives Docker a config of its own that already names the registry, so no keychain helper is chosen,
// keeps the agent's context and plugins, and builds with a builder of its own: the agent's default one cannot
// make an image for two platforms.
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
	calls := filepath.Join(t.TempDir(), "calls")
	// Every call is logged. $FAIL_RM makes the removal of the builder fail.
	docker := "#!/usr/bin/env bash\necho \"$*\" >> \"$CALLS\"\n" +
		"if [ -n \"${FAIL_RM:-}\" ] && [ \"$1 $2\" = \"buildx rm\" ]; then exit 1; fi\necho desktop-linux\n"
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(docker), 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	script := "set -euo pipefail\n" + strings.Join(lines, "\n") +
		"\ncp \"$DOCKER_CONFIG/config.json\" \"$COPY\"\necho \"dir=$DOCKER_CONFIG\"\n" +
		"test -L \"$DOCKER_CONFIG/cli-plugins\" && test -L \"$DOCKER_CONFIG/contexts\"\necho \"builder=$BUILDX_BUILDER\"\n"
	out, err := command(repoPath(t), []string{"HOME=" + home, "COPY=" + copied, "CALLS=" + calls, "PATH=" + bin + ":" + os.Getenv("PATH")}, "bash", "-c", script)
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
	made, err := os.ReadFile(calls) //nolint:gosec // a temp file
	if err != nil {
		t.Fatal(err)
	}
	create := "buildx create --name wink-cli-release --driver docker-container --driver-opt image=moby/buildkit:v"
	before, after2, created := strings.Cut(string(made), create)
	if !strings.Contains(out, "builder=wink-cli-release") || !created {
		t.Fatalf("no builder for two platforms:\n%s\n%s", out, made)
	}
	if line, _, _ := strings.Cut(after2, "\n"); !strings.Contains(line, "@sha256:") {
		t.Errorf("the builder image is not pinned by digest: %s", line)
	}
	// A run that was killed leaves its builder container, which buildx would take over by name.
	for _, leftover := range []string{"rm -f -v buildx_buildkit_wink-cli-release0\n", "volume rm buildx_buildkit_wink-cli-release0_state\n"} {
		if !strings.Contains(before, leftover) {
			t.Errorf("a leftover builder is not removed (%q):\n%s", leftover, made)
		}
	}
	if strings.Contains(out, "WARN") {
		t.Errorf("a clean removal warned:\n%s", out)
	}
	if last := strings.Split(strings.TrimSpace(string(made)), "\n"); last[len(last)-1] != "buildx rm wink-cli-release" {
		t.Errorf("the builder was left on the agent:\n%s", made)
	}
	_, dir, _ := strings.Cut(out, "dir=")
	dir, _, _ = strings.Cut(dir, "\n")
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the config, which holds the login, was left behind: %s", dir)
	}

	out, err = command(repoPath(t), []string{"HOME=" + home, "COPY=" + copied, "CALLS=" + calls, "FAIL_RM=1", "PATH=" + bin + ":" + os.Getenv("PATH")}, "bash", "-c", script)
	if err != nil || !strings.Contains(out, "WARN: the builder wink-cli-release was not removed") {
		t.Errorf("a builder left on the agent must be said, without failing the deployment: %v\n%s", err, out)
	}
}
