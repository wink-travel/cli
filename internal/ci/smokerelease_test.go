package ci

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// releaseDist is a dist directory holding the archive goreleaser makes for this machine, with the stub wink in it.
func releaseDist(t *testing.T, target string) string {
	t.Helper()
	dist, content := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(content, "wink"), []byte(strings.Replace(stub, "\n", "\nenv > \"$CALLS.env\"\n", 1)), 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	archive := filepath.Join(dist, "wink_1.2.3_"+target+".tar.gz")
	if out, err := command(content, nil, "tar", "-czf", archive, "wink"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return dist
}

func runReleaseSmoke(t *testing.T, dist string, env ...string) (out, calls string, err error) {
	t.Helper()
	log := filepath.Join(t.TempDir(), "calls.txt")
	env = append([]string{"CALLS=" + log}, env...)
	env = append(env, "WINK_E2E_REPORT="+filepath.Join(t.TempDir(), "report.txt"), "WINK_BIN=/nonexistent/wink",
		"WINK_E2E_RETRY_WAIT=0", "WINK_CLIENT_ID=staging-client", "WINK_CLIENT_SECRET=staging-secret-value")
	out, err = command(repoPath(t), env, "bash", repoPath(t, "scripts", "smoke-release.sh"), dist)
	made, _ := os.ReadFile(log) //nolint:gosec // a temp file
	return out, string(made), err
}

// The binary out of the archive is what runs, whatever WINK_BIN the caller has.
func TestReleaseSmokeRunsTheBinaryOfTheArchive(t *testing.T) {
	out, calls, err := runReleaseSmoke(t, releaseDist(t, runtime.GOOS+"_"+runtime.GOARCH))
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(calls, "webhooks create") || !strings.Contains(out, "all steps passed") {
		t.Errorf("the smoke suite did not run on the archived binary:\n%s\n%s", out, calls)
	}
}

// The binary under test gets the staging client and no other secret of the build, under any name.
func TestReleaseSmokeKeepsTheBuildSecretsFromTheBinary(t *testing.T) {
	seen := filepath.Join(t.TempDir(), "seen")
	out, _, err := runReleaseSmoke(t, releaseDist(t, runtime.GOOS+"_"+runtime.GOARCH), "CALLS="+seen,
		"COSIGN_PRIVATE_KEY=leak-1", "bamboo_COSIGN_PRIVATE_KEY=leak-2", "bamboo_COSIGN_PASSWORD=leak-3",
		"bamboo_GHCR_TOKEN=leak-4", "GH_TOKEN=leak-5", "bamboo_E2E_STAGING_CLIENT_SECRET=leak-6")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	environment, err := os.ReadFile(seen + ".env") //nolint:gosec // a temp file
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(environment), "leak-") {
		t.Error("a secret of the build reached the binary under test")
	}
	if !strings.Contains(string(environment), "WINK_CLIENT_SECRET=staging-secret-value") {
		t.Error("the staging client did not reach the binary under test")
	}
}

func TestReleaseSmokeFailsWhenStagingRefusesTheBinary(t *testing.T) {
	out, _, err := runReleaseSmoke(t, releaseDist(t, runtime.GOOS+"_"+runtime.GOARCH), "BREAK=payment ledger")
	if err == nil {
		t.Fatalf("a broken request passed:\n%s", out)
	}
}

func TestReleaseSmokeFailsWithoutAnArchiveForThisMachine(t *testing.T) {
	out, calls, err := runReleaseSmoke(t, releaseDist(t, "plan9_mips"))
	if err == nil || !strings.Contains(out, "no archive for") || calls != "" {
		t.Fatalf("want a failure that says there is no archive, got %v\n%s\n%s", err, out, calls)
	}
}
