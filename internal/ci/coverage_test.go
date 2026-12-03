package ci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// profile is a cover profile of two blocks of one statement each in one file; covered says how many
// of them ran.
func profile(file string, covered int) string {
	lines := []string{"mode: atomic"}
	for i, n := range []int{1, 0} {
		count := 0
		if i < covered {
			count = n + 1
		}
		lines = append(lines, "github.com/wink-travel/cli/"+file+":1.1,2.2 1 "+string(rune('0'+count)))
	}
	return strings.Join(lines, "\n") + "\n"
}

func gate(t *testing.T, content string, extra ...string) (string, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cover.out")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	args := append([]string{repoPath(t, "scripts", "coverage-gate.sh"), path}, extra...)
	return command(repoPath(t), nil, "bash", args...)
}

func TestCoverageGatePassesAtTheMinimum(t *testing.T) {
	if out, err := gate(t, profile("internal/x/x.go", 2)); err != nil {
		t.Fatalf("full coverage failed the gate: %v\n%s", err, out)
	}
	if out, err := gate(t, profile("internal/x/x.go", 1), "50"); err != nil {
		t.Fatalf("50%% did not pass a minimum of 50: %v\n%s", err, out)
	}
}

func TestCoverageGateFailsBelowTheMinimum(t *testing.T) {
	out, err := gate(t, profile("internal/x/x.go", 1))
	if err == nil {
		t.Fatalf("50%% passed the default minimum of 80:\n%s", out)
	}
	if !strings.Contains(out, "coverage gate FAILED") {
		t.Errorf("the failure does not say what failed:\n%s", out)
	}
}

// Generated code must not move the total in either direction.
func TestCoverageGateLeavesOutGeneratedCode(t *testing.T) {
	content := profile("internal/x/x.go", 2) + "github.com/wink-travel/cli/internal/cmd/generated/a.go:1.1,2.2 100 0\n"
	if out, err := gate(t, content); err != nil {
		t.Fatalf("uncovered generated code failed the gate: %v\n%s", err, out)
	}
}
