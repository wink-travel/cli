package ci

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var formulaSystems = []string{"darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64"}

// digest is a distinct, well-formed SHA-256 for the n-th archive.
func digest(n int) string { return strings.Repeat(string("abcdef"[n]), 64) }

// checksums is a release's checksums.txt: the four archives the formula uses, and files it must leave out.
func checksums() string {
	var b strings.Builder
	for i, system := range formulaSystems {
		b.WriteString(digest(i) + "  wink_1.2.3_" + system + ".tar.gz\n")
		b.WriteString(digest(4) + "  wink_1.2.3_" + system + ".tar.gz.sbom.json\n")
	}
	b.WriteString(digest(5) + "  wink_1.2.3_windows_amd64.zip\n")
	return b.String()
}

func renderFormula(t *testing.T, tag, sums string) (string, string, error) {
	t.Helper()
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "TAG"), tag+"\n", 0o600)
	mustWrite(t, filepath.Join(dir, "checksums.txt"), sums, 0o600)
	var stdout, stderr strings.Builder
	cmd := exec.Command(repoPath(t, "scripts", "render-formula.sh"), dir) //nolint:gosec,noctx // fixed test inputs
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func TestFormulaHasEverySystem(t *testing.T) {
	formula, stderr, err := renderFormula(t, "v1.2.3", checksums())
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	blocks := []struct{ os, cpu, system string }{
		{"on_macos", "on_intel", "darwin_amd64"}, {"on_macos", "on_arm", "darwin_arm64"},
		{"on_linux", "on_intel", "linux_amd64"}, {"on_linux", "on_arm", "linux_arm64"},
	}
	for i, b := range blocks {
		_, osBlock, found := strings.Cut(formula, "  "+b.os+" do\n")
		if !found {
			t.Fatalf("no %s block:\n%s", b.os, formula)
		}
		osBlock, _, _ = strings.Cut(osBlock, "\n  end\n")
		_, cpuBlock, found := strings.Cut(osBlock, "    "+b.cpu+" do\n")
		cpuBlock, _, _ = strings.Cut(cpuBlock, "\n    end")
		want := "      url \"https://github.com/wink-travel/cli/releases/download/v1.2.3/wink_1.2.3_" + b.system + ".tar.gz\"\n" +
			"      sha256 \"" + digest(i) + "\""
		if !found || cpuBlock != want {
			t.Errorf("%s/%s holds %q, want %q", b.os, b.cpu, cpuBlock, want)
		}
	}
	for _, want := range []string{
		"class WinkCli < Formula\n",
		`desc "Command-line interface for the Wink Platform"`,
		`homepage "https://github.com/wink-travel/cli"`,
		`license "Apache-2.0"`,
		`bin.install "wink"`,
		`generate_completions_from_executable(bin/"wink", "completion")`,
		`assert_match version.to_s, shell_output("#{bin}/wink --version")`,
	} {
		if !strings.Contains(formula, want) {
			t.Errorf("the formula lacks %q", want)
		}
	}
	if strings.Contains(formula, "windows") || strings.Contains(formula, "sbom") {
		t.Errorf("only the four archives belong in the formula:\n%s", formula)
	}
}

func TestFormulaIsValidRuby(t *testing.T) {
	if _, err := exec.LookPath("ruby"); err != nil {
		t.Skip("no ruby")
	}
	formula, stderr, err := renderFormula(t, "v1.2.3", checksums())
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	path := filepath.Join(t.TempDir(), "wink-cli.rb")
	mustWrite(t, path, formula, 0o600)
	if out, err := command(filepath.Dir(path), nil, "ruby", "-c", path); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}

func TestFormulaRefusesBadInput(t *testing.T) {
	arm := digest(1) + "  wink_1.2.3_darwin_arm64.tar.gz\n"
	for name, in := range map[string]struct{ tag, sums string }{
		"release candidate": {"v1.2.3-rc.1", checksums()},
		"tag without v":     {"1.2.3", checksums()},
		"no tag":            {"", checksums()},
		"missing archive":   {"v1.2.3", strings.Replace(checksums(), arm, "", 1)},
		"short digest":      {"v1.2.3", strings.Replace(checksums(), arm, "abc  wink_1.2.3_darwin_arm64.tar.gz\n", 1)},
		"other release":     {"v1.2.4", checksums()},
	} {
		formula, stderr, err := renderFormula(t, in.tag, in.sums)
		if err == nil || formula != "" || !strings.Contains(stderr, "ERROR:") {
			t.Errorf("%s: want a failure that prints no formula, got err=%v\n%q\n%s", name, err, formula, stderr)
		}
	}
}
