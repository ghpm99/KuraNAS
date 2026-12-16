//go:build windows

package claudecli

import (
	"os/exec"
	"strconv"
)

func configureProcessTree(command *exec.Cmd) {
	command.Cancel = func() error {
		return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid)).Run()
	}
}
