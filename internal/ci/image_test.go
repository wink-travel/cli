package ci

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeDocker stands in for docker: it logs every command line (never stdin) and, for a build, writes the
// metadata file the real one would.
const fakeDocker = `#!/bin/bash
echo "docker $*" >> "$FAKE_LOG"
case "$1 $2" in
  "login ghcr.io") cat > /dev/null ;;
  "logout ghcr.io") ;;
  "buildx imagetools")
    [[ -z "${FAKE_INSPECT_ERROR:-}" ]] || { echo "ERROR: $FAKE_INSPECT_ERROR" >&2; exit 1; }
    [[ -n "${FAKE_PUBLISHED:-}" ]] || { echo "ERROR: $4: not found" >&2; exit 1; }
    [[ "$*" != *--format* ]] || echo sha256:def456 ;;
  "buildx build")
    while [[ $# -gt 0 ]]; do
      [[ "$1" != --metadata-file ]] || echo '{"containerimage.digest": "sha256:abc123"}' > "$2"
      shift
    done ;;
  *) exit 64 ;;
esac
`

const fakeCosign = `#!/bin/bash
echo "cosign $*" >> "$FAKE_LOG"
[[ "$1" != verify || -z "${FAKE_UNSIGNED:-}" ]] || exit 1
`

type image struct {
	dir, log string
	env      []string
}

func newImage(t *testing.T) image {
	t.Helper()
	root := t.TempDir()
	img := image{dir: filepath.Join(root, "out"), log: filepath.Join(root, "log")}
	bin := filepath.Join(root, "bin")
	mustWrite(t, filepath.Join(bin, "docker"), fakeDocker, 0o700)
	mustWrite(t, filepath.Join(bin, "cosign"), fakeCosign, 0o700)
	mustWrite(t, filepath.Join(img.dir, "TAG"), "v1.2.3\n", 0o600)
	mustWrite(t, filepath.Join(img.dir, "Dockerfile"), "FROM scratch\n", 0o600)
	mustWrite(t, filepath.Join(img.dir, "cosign.pub"), "public", 0o600)
	for _, arch := range []string{"amd64", "arm64"} {
		stage := filepath.Join(root, "stage-"+arch)
		mustWrite(t, filepath.Join(stage, "wink"), "binary "+arch, 0o700)
		archive := filepath.Join(img.dir, "wink_1.2.3_linux_"+arch+".tar.gz")
		if out, err := exec.Command("tar", "-czf", archive, "-C", stage, "wink").CombinedOutput(); err != nil { //nolint:gosec,noctx // fixed test inputs
			t.Fatalf("%v\n%s", err, out)
		}
	}
	img.env = []string{
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"FAKE_LOG=" + img.log, "GHCR_TOKEN=ghp_secret_token", "COSIGN_PRIVATE_KEY=key",
		"FAKE_PUBLISHED=",
	}
	return img
}

func (i image) run(t *testing.T) (string, string, error) {
	t.Helper()
	out, err := command(i.dir, i.env, repoPath(t, "scripts", "push-image.sh"), i.dir)
	logged, readErr := os.ReadFile(i.log)
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}
	return out, string(logged), err
}

func TestImageIsBuiltForBothArchesPushedAndSignedByDigest(t *testing.T) {
	out, logged, err := newImage(t).run(t)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{
		"--platform linux/amd64,linux/arm64", "--tag ghcr.io/wink-travel/cli:1.2.3", "--tag ghcr.io/wink-travel/cli:latest", "--push",
		"cosign sign --key env://COSIGN_PRIVATE_KEY", "ghcr.io/wink-travel/cli@sha256:abc123",
	} {
		if !strings.Contains(logged, want) {
			t.Errorf("log lacks %q:\n%s", want, logged)
		}
	}
	if !strings.Contains(logged, "docker logout ghcr.io") {
		t.Errorf("the login must be removed again:\n%s", logged)
	}
	if strings.Contains(logged+out, "ghp_secret_token") {
		t.Errorf("the token must not be on a command line or in the output:\n%s\n%s", logged, out)
	}
}

func TestImageAlreadyPublishedIsLeftAlone(t *testing.T) {
	img := newImage(t)
	img.env = append(img.env, "FAKE_PUBLISHED=1")
	out, logged, err := img.run(t)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if strings.Contains(logged, "buildx build") || strings.Contains(logged, "cosign sign") {
		t.Errorf("nothing may be built, pushed or signed again:\n%s", logged)
	}
	if !strings.Contains(logged, "docker logout ghcr.io") {
		t.Errorf("the login must be removed also when nothing is pushed:\n%s", logged)
	}
	if !strings.Contains(out, "already published") {
		t.Errorf("should say why it stopped: %s", out)
	}
}

// Whoever can write to the registry could have put the image there, so one this release cannot prove it
// signed is never given a signature: the run fails and says what to do.
func TestImagePublishedWithoutASignatureIsRefused(t *testing.T) {
	img := newImage(t)
	img.env = append(img.env, "FAKE_PUBLISHED=1", "FAKE_UNSIGNED=1")
	out, logged, err := img.run(t)
	if err == nil {
		t.Fatalf("expected failure\n%s\n%s", logged, out)
	}
	if strings.Contains(logged, "buildx build") || strings.Contains(logged, "cosign sign") {
		t.Errorf("nothing may be built or signed:\n%s", logged)
	}
	for _, want := range []string{"could not verify the signature", "run this deployment again", "delete", "ghcr.io/wink-travel/cli:1.2.3"} {
		if !strings.Contains(out, want) {
			t.Errorf("the error lacks %q: %s", want, out)
		}
	}
}

// Only "not found" means the version is free. Anything else could be hiding a published image.
func TestImageIsNotPushedWhenTheRegistryCannotBeRead(t *testing.T) {
	for _, failure := range []string{"unexpected status: 503 Service Unavailable", "context not found", "denied"} {
		img := newImage(t)
		img.env = append(img.env, "FAKE_INSPECT_ERROR="+failure)
		out, logged, err := img.run(t)
		if err == nil || strings.Contains(logged, "buildx build") || strings.Contains(logged, "cosign") {
			t.Errorf("%s: expected failure before anything is built, got err=%v\n%s\n%s", failure, err, logged, out)
		}
		if !strings.Contains(out, failure) {
			t.Errorf("the registry's error must be shown: %s", out)
		}
	}
}

func TestImageNeedsItsSecrets(t *testing.T) {
	for _, name := range []string{"GHCR_TOKEN", "COSIGN_PRIVATE_KEY"} {
		img := newImage(t)
		img.env = append(img.env, name+"=")
		if out, logged, err := img.run(t); err == nil || strings.Contains(logged, "docker") {
			t.Errorf("without %s: expected failure before any docker call, got err=%v\n%s\n%s", name, err, logged, out)
		}
	}
}

func TestImageNeedsBothLinuxArchives(t *testing.T) {
	img := newImage(t)
	if err := os.Remove(filepath.Join(img.dir, "wink_1.2.3_linux_arm64.tar.gz")); err != nil {
		t.Fatal(err)
	}
	out, logged, err := img.run(t)
	if err == nil || strings.Contains(logged, "buildx build") {
		t.Fatalf("expected failure before the build, got err=%v\n%s\n%s", err, logged, out)
	}
}
