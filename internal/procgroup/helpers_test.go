package procgroup

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestKillHelpersStopsWhatIsRunning(t *testing.T) {
	command := exec.CommandContext(t.Context(), os.Args[0], "-test.run=TestHelperProcess") //nolint:gosec // the test binary
	command.Env = append(os.Environ(), "WINK_HELPER=hang")
	Detach(command)
	done := make(chan error, 1)
	go func() { done <- Run(command) }()
	deadline := time.After(10 * time.Second)
	for {
		KillHelpers()
		select {
		case err := <-done:
			if err == nil {
				t.Error("it was not stopped")
			}
			KillHelpers()
			return
		case <-deadline:
			t.Fatal("still running")
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func TestRunReportsAMissingProgram(t *testing.T) {
	if err := Run(exec.CommandContext(t.Context(), "/nonexistent/program")); err == nil {
		t.Error("no error")
	}
}

func TestHelperProcess(_ *testing.T) {
	if os.Getenv("WINK_HELPER") == "hang" {
		time.Sleep(time.Minute)
	}
}
