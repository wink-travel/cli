package ci

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeGH stands in for the GitHub CLI: it serves $FAKE_ASSETS, and logs uploaded file names and, when the
// release is published, "published:<flags>".
const fakeGH = `#!/bin/bash
case "$1 $2" in
  "release view")
    [[ -z "${FAKE_NO_RELEASE:-}" ]] || exit 1
    case "$*" in
      *isDraft*) echo "${FAKE_DRAFT:-false}" ;;
      *--json*) cat "$FAKE_ASSETS" ;;
    esac
    ;;
  "release upload")
    [[ "${FAKE_FAIL_UPLOAD:-}" != "$(basename "$4")" ]] || exit 1
    basename "$4" >> "$FAKE_LOG" ;;
  "release edit")
    shift 3
    echo "published:$(tr -d ' ' <<< "$*")" >> "$FAKE_LOG" ;;
  *) exit 64 ;;
esac
`

type upload struct {
	dir, assets, log string
	env              []string
}

func newUpload(t *testing.T) upload {
	t.Helper()
	root := t.TempDir()
	u := upload{dir: filepath.Join(root, "out"), assets: filepath.Join(root, "assets"), log: filepath.Join(root, "log")}
	bin := filepath.Join(root, "bin")
	mustWrite(t, filepath.Join(bin, "gh"), fakeGH, 0o700)
	mustWrite(t, filepath.Join(u.dir, "TAG"), "v1.2.3\n", 0o600)
	mustWrite(t, filepath.Join(u.dir, "checksums.txt"), "sums", 0o600)
	mustWrite(t, filepath.Join(u.dir, "wink_linux.tar.gz"), "linux", 0o600)
	mustWrite(t, filepath.Join(u.dir, "wink_windows.zip"), "windows", 0o600)
	mustWrite(t, filepath.Join(u.dir, "wink_linux.tar.gz.sbom.json"), "sbom1", 0o600)
	mustWrite(t, filepath.Join(u.dir, "wink_windows.zip.sbom.json"), "sbom2", 0o600)
	mustWrite(t, filepath.Join(u.dir, "checksums.txt.bundle"), "sig", 0o600)
	mustWrite(t, u.assets, "", 0o600)
	u.env = []string{
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"FAKE_ASSETS=" + u.assets, "FAKE_LOG=" + u.log,
	}
	return u
}

func mustWrite(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil { //nolint:gosec // paths under t.TempDir()
		t.Fatal(err)
	}
}

func (u upload) run(t *testing.T) (string, []string, error) {
	t.Helper()
	out, err := command(u.dir, u.env, repoPath(t, "scripts", "upload-release.sh"), u.dir)
	logged, readErr := os.ReadFile(u.log)
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}
	return out, strings.Fields(string(logged)), err
}

func asset(name, content string) string {
	return fmt.Sprintf("%s uploaded sha256:%x\n", name, sha256.Sum256([]byte(content)))
}

func TestUploadSendsChecksumsLast(t *testing.T) {
	out, uploaded, err := newUpload(t).run(t)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	want := "wink_linux.tar.gz wink_windows.zip wink_linux.tar.gz.sbom.json wink_windows.zip.sbom.json checksums.txt.bundle checksums.txt"
	if got := strings.Join(uploaded, " "); got != want {
		t.Errorf("uploaded %q, want %q", got, want)
	}
}

func TestUploadRerunSkipsIdenticalAssets(t *testing.T) {
	u := newUpload(t)
	mustWrite(t, u.assets, asset("wink_linux.tar.gz", "linux"), 0o600)
	out, uploaded, err := u.run(t)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	want := "wink_windows.zip wink_linux.tar.gz.sbom.json wink_windows.zip.sbom.json checksums.txt.bundle checksums.txt"
	if got := strings.Join(uploaded, " "); got != want {
		t.Errorf("uploaded %q, want %q", got, want)
	}
}

func TestUploadNeedsTheSignatureAndOneSBOMPerArchive(t *testing.T) {
	for _, missing := range []string{"checksums.txt.bundle", "wink_windows.zip.sbom.json"} {
		u := newUpload(t)
		if err := os.Remove(filepath.Join(u.dir, missing)); err != nil {
			t.Fatal(err)
		}
		out, uploaded, err := u.run(t)
		if err == nil || len(uploaded) != 0 {
			t.Errorf("without %s: expected failure with no uploads, got err=%v uploads=%v\n%s", missing, err, uploaded, out)
		}
	}
}

func TestUploadRefusesToReplaceADifferentAsset(t *testing.T) {
	u := newUpload(t)
	mustWrite(t, u.assets, asset("wink_windows.zip", "something else"), 0o600)
	out, uploaded, err := u.run(t)
	if err == nil {
		t.Fatalf("expected failure, got success\n%s", out)
	}
	if len(uploaded) != 0 {
		t.Errorf("nothing may be uploaded on a mismatch, got %v", uploaded)
	}
}

func TestUploadExplainsHowToClearAHalfUploadedAsset(t *testing.T) {
	u := newUpload(t)
	mustWrite(t, u.assets, "wink_windows.zip starter \n", 0o600)
	out, uploaded, err := u.run(t)
	if err == nil || len(uploaded) != 0 {
		t.Fatalf("expected failure with no uploads, got err=%v uploads=%v\n%s", err, uploaded, out)
	}
	if !strings.Contains(out, "gh release delete-asset v1.2.3 wink_windows.zip") {
		t.Errorf("error should say how to recover: %s", out)
	}
}

func TestUploadPublishesADraftOnceItHasEverything(t *testing.T) {
	u := newUpload(t)
	u.env = append(u.env, "FAKE_DRAFT=true")
	out, logged, err := u.run(t)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := strings.Join(logged[len(logged)-2:], " "); got != "checksums.txt published:--repowink-travel/cli--draft=false--latest" {
		t.Errorf("the release must be published after the last file, got %v", logged)
	}

	u = newUpload(t)
	u.env = append(u.env, "FAKE_DRAFT=true", "FAKE_FAIL_UPLOAD=checksums.txt")
	if out, logged, err := u.run(t); err == nil || strings.Contains(strings.Join(logged, " "), "published") {
		t.Errorf("a failed upload must leave the draft: err=%v %v\n%s", err, logged, out)
	}
}

func TestUploadFailsWhenThereIsNoRelease(t *testing.T) {
	u := newUpload(t)
	u.env = append(u.env, "FAKE_NO_RELEASE=1")
	out, uploaded, err := u.run(t)
	if err == nil || len(uploaded) != 0 {
		t.Fatalf("expected failure with no uploads, got err=%v uploads=%v\n%s", err, uploaded, out)
	}
	if !strings.Contains(out, "v1.2.3") {
		t.Errorf("error should name the tag: %s", out)
	}
}
