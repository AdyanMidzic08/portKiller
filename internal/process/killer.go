package process

import (
	"os/exec"
)

func Kill(PID string) error {
	cmd := exec.Command("kill", PID)
	return cmd.Run()
}
