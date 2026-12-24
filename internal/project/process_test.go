package project

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestStoppedCheckLeavesNoProcess runs this binary as a check that starts a
// child, and requires the child to end with the check.
func TestStoppedCheckLeavesNoProcess(t *testing.T) {
	const roleVariable, fileVariable = "VT_TEST_PROCESS_ROLE", "VT_TEST_PROCESS_FILE"
	file := os.Getenv(fileVariable)
	switch os.Getenv(roleVariable) {
	case "check":
		child := exec.Command(os.Args[0], "-test.run=^TestStoppedCheckLeavesNoProcess$")
		child.Env = append(os.Environ(), roleVariable+"=child")
		child.Run()
		return
	case "child":
		for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			os.WriteFile(file, []byte(time.Now().String()), 0o600)
		}
		return
	}
	for _, name := range []string{"timeout", "interruption"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			file := filepath.Join(t.TempDir(), "alive")
			plan := VerificationPlan{Root: t.TempDir(), ResultFormat: "exit-code", TimeoutSeconds: 60,
				Command:     []string{os.Args[0], "-test.run=^TestStoppedCheckLeavesNoProcess$"},
				environment: append(verificationEnvironment(), roleVariable+"=check", fileVariable+"="+file)}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			want := "ERROR"
			if name == "timeout" {
				plan.TimeoutSeconds, want = 3, "TIMEOUT"
			} else {
				go func() {
					for ctx.Err() == nil {
						if _, err := os.Stat(file); err == nil {
							cancel()
						}
						time.Sleep(10 * time.Millisecond)
					}
				}()
			}
			if got := runCommand(ctx, plan).Outcome; got != want {
				t.Fatalf("got %s, want %s", got, want)
			}
			time.Sleep(200 * time.Millisecond)
			last, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("the child never started: %v", err)
			}
			time.Sleep(300 * time.Millisecond)
			if now, _ := os.ReadFile(file); string(now) != string(last) {
				t.Error("the child of a stopped check is still running")
			}
		})
	}
}
