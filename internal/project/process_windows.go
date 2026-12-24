package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// stopWithChildren makes a canceled command also stop the processes it
// started. Killing only go test, for example, leaves its test binary running.
func stopWithChildren(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		taskkill := filepath.Join(os.Getenv("SystemRoot"), "System32", "taskkill.exe")
		if exec.Command(taskkill, "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run() == nil {
			return nil
		}
		return cmd.Process.Kill()
	}
}
