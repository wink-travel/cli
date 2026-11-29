package procgroup

import (
	"os"
	"os/exec"
	"sync"
)

var (
	mu      sync.Mutex
	helpers = map[*os.Process]bool{}
)

// Run runs a detached helper to its end. While it runs, KillHelpers can stop it: it does not get
// the terminal's interrupt, and must not be left behind when wink is made to end at once.
func Run(command *exec.Cmd) error {
	if err := command.Start(); err != nil {
		return err
	}
	mu.Lock()
	helpers[command.Process] = true
	mu.Unlock()
	defer func() {
		mu.Lock()
		delete(helpers, command.Process)
		mu.Unlock()
	}()
	return command.Wait()
}

// KillHelpers stops every helper that is running.
func KillHelpers() {
	mu.Lock()
	defer mu.Unlock()
	for process := range helpers {
		// One that has just ended needs no killing.
		_ = process.Kill()
	}
}
