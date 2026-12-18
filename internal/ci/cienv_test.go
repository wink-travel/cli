package ci

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// The build agent's sh is dash, which does not pass arguments to a sourced file: ". scripts/ci-env.sh staging"
// stopped every job that used it with "usage". The channel is read from CI_CHANNEL.
func TestCIEnvReadsTheChannelFromAVariableInDash(t *testing.T) {
	dash, err := exec.LookPath("dash")
	if err != nil {
		t.Skip("dash is not installed")
	}
	for _, channel := range []string{"staging", "production"} {
		out, err := command(repoPath(t), []string{"HOME=/tmp/ci-env-test"}, dash, "-c",
			"CI_CHANNEL="+channel+" . scripts/ci-env.sh && echo $GOCACHE")
		if err != nil || !strings.Contains(out, "/wink-cli/"+channel+"/") {
			t.Errorf("%s: %v\n%s", channel, err, out)
		}
	}
	if out, err := command(repoPath(t), nil, dash, "-c", ". scripts/ci-env.sh"); err == nil || !strings.Contains(out, "usage") {
		t.Errorf("without a channel the script must stop and say how to use it: %v\n%s", err, out)
	}
}

// The agent's sh is dash, where $(<file) expands to nothing: the release step then ran "git tag ”" (CLI-CLI-31).
func TestSpecsNeverReadAFileWithRedirectSubstitution(t *testing.T) {
	if found := regexp.MustCompile(`\$\(<`).FindAllString(specs(t), -1); found != nil {
		t.Errorf("dash expands $(<file) to nothing: use $(cat file) (%d found)", len(found))
	}
}

func TestSpecsNeverPassTheChannelAsAnArgument(t *testing.T) {
	if found := regexp.MustCompile(`\. scripts/ci-env\.sh \S`).FindAllString(specs(t), -1); found != nil {
		t.Errorf("dash drops the argument of a sourced file: use CI_CHANNEL=<channel> . scripts/ci-env.sh (%v)", found)
	}
}
