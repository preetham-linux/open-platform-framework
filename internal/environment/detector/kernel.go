package detector

import (
	"os/exec"
	"strings"
)

func DetectKernel() string {
	out, err := exec.Command("uname", "-r").Output()
	if err != nil {
		return "Unknown"
	}

	return strings.TrimSpace(string(out))
}
