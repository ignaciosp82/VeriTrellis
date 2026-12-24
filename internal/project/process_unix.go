//go:build !windows

package project

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// stopWithChildren makes a canceled command also stop the processes it
// started. Killing only go test, for example, leaves its test binary running.
func stopWithChildren(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}
