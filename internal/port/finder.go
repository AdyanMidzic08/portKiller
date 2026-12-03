package port

import (
	"fmt"
	"os/exec"
	"strings"
)

func Find(port int) (string,error) {
	target := fmt.Sprintf(":%d", port)

	cmd := exec.Command("lsof", "-t", "-i", target)

	output, error := cmd.Output()
	if(error != nil) {
		return "", error
	}

	pids := strings.TrimSpace(string(output))
	return pids, nil
}
