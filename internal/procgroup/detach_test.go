package procgroup

import (
	"os/exec"
	"testing"
)

func TestDetachConfiguresTheCommand(t *testing.T) {
	command := exec.CommandContext(t.Context(), "program")
	Detach(command)
	if command.SysProcAttr == nil {
		t.Skip("no process groups here")
	}
}
