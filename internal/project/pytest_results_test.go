package project

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPytestRunner(t *testing.T) {
	python, err := exec.LookPath("python")
	if err != nil {
		t.Skip("Python is unavailable")
	}
	if err := exec.Command(python, "-B", "-m", "pytest", "--version").Run(); err != nil {
		t.Skip("pytest is unavailable in the selected Python environment")
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", "pytest", "tests", "test_views.py"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	data = append(data, []byte(`

@pytest.mark.parametrize("view", ["compact", "expanded"])
def test_guard(view):
    from pathlib import Path
    Path("unexpected-execution").touch()
`)...)
	if err := os.WriteFile(filepath.Join(root, "test_views.py"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ node, want string }{
		{"test_restore[compact]", "PASSED"},
		{"test_restore[expanded]", "FAILED"},
		{"test_skipped", "SKIPPED"},
		{"test_expected_failure", "SKIPPED"},
		{"test_setup_error", "ERROR"},
		{"test_missing", "ERROR"},
		{"test_restore", "ERROR"},
		{"test_guard", "ERROR"},
	} {
		t.Run(tt.node, func(t *testing.T) {
			selector := "test_views.py::" + tt.node
			cfg := configuration{Profiles: map[string]verificationProfile{
				"pytest": {Selector: selector, Command: []string{python}, TimeoutSeconds: 30, ResultFormat: "pytest"},
			}}
			cfg.Security.ExecutionMode, cfg.Security.AllowNetwork = "local", true
			profile, err := resolveProfile(context.Background(), cfg, "pytest")
			if err != nil {
				t.Fatal(err)
			}
			result := runCommand(context.Background(), VerificationPlan{
				Root: root, Selector: selector, Command: profile.command, ResultFormat: profile.ResultFormat,
				TimeoutSeconds: profile.TimeoutSeconds, environment: verificationEnvironment(),
			})
			if result.Outcome != tt.want {
				t.Fatalf("got %s, want %s (exit code: %v)", result.Outcome, tt.want, result.ExitCode)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(root, "unexpected-execution")); !os.IsNotExist(err) {
		t.Fatalf("ambiguous selection executed a test or could not be inspected: %v", err)
	}
}

func TestPytestOutcomeRejectsWrongOrIncompleteReport(t *testing.T) {
	file := filepath.Join(t.TempDir(), "result.json")
	report := `{"selector":"test_views.py::test_restore","collected":1,"matched":1,"exit_code":0,
		"phases":{"setup":"passed","call":"passed","teardown":"passed"}}`
	if err := os.WriteFile(file, []byte(report), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := pytestOutcome(file, "test_views.py::test_different", 0); got != "ERROR" {
		t.Fatalf("wrong node returned %s", got)
	}
	if got := pytestOutcome(file, "test_views.py::test_restore", 1); got != "ERROR" {
		t.Fatalf("inconsistent exit code returned %s", got)
	}
}
