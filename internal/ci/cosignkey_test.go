package ci

import (
	"strings"
	"testing"
)

// cosignKeySteps are the lines of the production specs that rebuild the signing key, one block per script.
func cosignKeySteps(t *testing.T) []string {
	t.Helper()
	var blocks []string
	rest := specs(t)
	for {
		_, after, found := strings.Cut(rest, "# >>> signing key")
		if !found {
			return blocks
		}
		block, tail, closed := strings.Cut(after, "# <<< signing key")
		if !closed {
			t.Fatal("a signing key block has no end")
		}
		lines := strings.Split(block, "\n")[1:]
		for i := range lines {
			lines[i] = strings.TrimSpace(lines[i])
		}
		blocks, rest = append(blocks, strings.Join(lines, "\n")), tail
	}
}

// A Bamboo variable holds one line, so the key arrives without its line breaks, and cosign cannot read that.
func TestSigningKeyGetsItsLineBreaksBack(t *testing.T) {
	blocks := cosignKeySteps(t)
	if len(blocks) != 2 {
		t.Fatalf("want the key rebuilt to sign the files and to sign the image, found %d blocks", len(blocks))
	}
	body := strings.Repeat("QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVo+", 4)
	var folded []string
	for rest := body; rest != ""; {
		n := min(64, len(rest))
		folded, rest = append(folded, rest[:n]), rest[n:]
	}
	const begin, end = "-----BEGIN ENCRYPTED SIGSTORE PRIVATE KEY-----", "-----END ENCRYPTED SIGSTORE PRIVATE KEY-----"
	want := begin + "\n" + strings.Join(folded, "\n") + "\n" + end

	for name, value := range map[string]string{
		"as written":          want + "\n",
		"spaces for breaks":   strings.ReplaceAll(want, "\n", " "),
		"breaks removed":      strings.ReplaceAll(want, "\n", ""),
		"backslash n":         strings.ReplaceAll(want, "\n", `\n`),
		"windows line breaks": strings.ReplaceAll(want, "\n", "\r\n"),
	} {
		for i, block := range blocks {
			out, err := command(repoPath(t), []string{"bamboo_COSIGN_PRIVATE_SECRET=" + value},
				"bash", "-c", "set -euo pipefail\n"+block+"\nprintf '%s' \"$COSIGN_PRIVATE_KEY\"")
			if err != nil || out != want {
				t.Errorf("block %d, %s: %v\n%q", i, name, err, out)
			}
		}
	}
}
