package ci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// signGH serves $FAKE_ASSETS as the release's files, and "downloads" a published bundle.
const signGH = `#!/bin/bash
echo "gh $*" >> "$FAKE_LOG"
case "$1 $2" in
  "release view")
    [[ -z "${FAKE_VIEW_FAIL:-}" ]] || exit 1
    printf '%s' "${FAKE_ASSETS:-}" ;;
  "release download")
    while [[ $# -gt 0 ]]; do [[ "$1" != -D ]] || echo published > "$2/checksums.txt.bundle"; shift; done ;;
  *) exit 64 ;;
esac
`

// signCosign writes the bundle it is asked for. $FAKE_BAD_SIGNATURE makes verification fail.
const signCosign = `#!/bin/bash
echo "cosign $*" >> "$FAKE_LOG"
case "$1" in
  sign-blob) for arg in "$@"; do [[ "$arg" != --bundle=* ]] || echo signed > "${arg#--bundle=}"; done ;;
  verify-blob) [[ -z "${FAKE_BAD_SIGNATURE:-}" ]] || exit 1 ;;
  *) exit 64 ;;
esac
`

func runSign(t *testing.T, env ...string) (string, string, string, error) {
	t.Helper()
	root := t.TempDir()
	dir, bin, log := filepath.Join(root, "out"), filepath.Join(root, "bin"), filepath.Join(root, "log")
	mustWrite(t, filepath.Join(bin, "gh"), signGH, 0o700)
	mustWrite(t, filepath.Join(bin, "cosign"), signCosign, 0o700)
	mustWrite(t, filepath.Join(dir, "TAG"), "v1.2.3\n", 0o600)
	mustWrite(t, filepath.Join(dir, "checksums.txt"), "sums", 0o600)
	mustWrite(t, filepath.Join(dir, "cosign.pub"), "public", 0o600)
	out, err := command(dir, append([]string{
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"FAKE_LOG=" + log, "GH_TOKEN=t", "COSIGN_PRIVATE_KEY=key", "COSIGN_PASSWORD=pw",
	}, env...), repoPath(t, "scripts", "sign-release.sh"), dir)
	logged, readErr := os.ReadFile(log) //nolint:gosec // paths under t.TempDir()
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}
	return dir, out, string(logged), err
}

func TestSignSignsAndVerifiesTheChecksums(t *testing.T) {
	dir, out, logged, err := runSign(t, "FAKE_ASSETS=wink_linux.tar.gz uploaded\n")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	bundle := filepath.Join(dir, "checksums.txt.bundle")
	sums := filepath.Join(dir, "checksums.txt")
	for _, want := range []string{
		"cosign sign-blob --key=env://COSIGN_PRIVATE_KEY --bundle=" + bundle + " --use-signing-config=false --tlog-upload=false --yes " + sums,
		"cosign verify-blob --key " + filepath.Join(dir, "cosign.pub") + " --bundle " + bundle + " --insecure-ignore-tlog " + sums,
	} {
		if !strings.Contains(logged, want) {
			t.Errorf("log lacks %q:\n%s", want, logged)
		}
	}
}

// A second signature would differ from the published one, which the upload refuses to replace.
func TestSignReusesThePublishedSignature(t *testing.T) {
	_, out, logged, err := runSign(t, "FAKE_ASSETS=checksums.txt.bundle uploaded\n")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if strings.Contains(logged, "sign-blob") || !strings.Contains(logged, "gh release download v1.2.3") || !strings.Contains(logged, "verify-blob") {
		t.Errorf("want the published bundle downloaded and verified:\n%s", logged)
	}
}

func TestSignFails(t *testing.T) {
	for _, failure := range []string{"FAKE_BAD_SIGNATURE=1", "FAKE_VIEW_FAIL=1", "COSIGN_PRIVATE_KEY=", "GH_TOKEN="} {
		_, out, logged, err := runSign(t, failure)
		if err == nil {
			t.Errorf("%s: expected failure\n%s\n%s", failure, logged, out)
		}
		if failure != "FAKE_BAD_SIGNATURE=1" && strings.Contains(logged, "sign-blob") {
			t.Errorf("%s: nothing may be signed:\n%s", failure, logged)
		}
	}
}
