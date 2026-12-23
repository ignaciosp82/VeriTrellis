package project

import (
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

//go:embed pytest_bridge.py
var pytestBridge string

func validatePytestProfile(profile verificationProfile) error {
	if len(profile.Command) != 1 {
		return errors.New("pytest profiles must configure only the Python interpreter in command")
	}
	file, node, ok := strings.Cut(profile.Selector, "::")
	if !ok || node == "" || !filepath.IsLocal(file) || path.Clean(file) != file ||
		strings.ContainsAny(file, `\:`) || !strings.HasSuffix(file, ".py") {
		return errors.New("pytest selectors must use a project-relative Python file and exact node ID, for example tests/test_views.py::test_restore")
	}
	return nil
}

func pytestOutcome(reportPath, selector string, exitCode int) string {
	data, err := readPytestFile(reportPath, 16<<10)
	if err != nil {
		return "ERROR"
	}
	return decodePytestOutcome(data, selector, exitCode)
}

func readPytestFile(reportPath string, limit int64) ([]byte, error) {
	if err := checkLocation(reportPath, false); err != nil {
		return nil, err
	}
	file, err := os.Open(reportPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = errors.New("the pytest report exceeds its size limit")
	}
	return data, err
}

func decodePytestOutcome(data []byte, selector string, exitCode int) string {
	var report struct {
		Selector        string            `json:"selector"`
		Collected       int               `json:"collected"`
		Matched         int               `json:"matched"`
		Phases          map[string]string `json:"phases"`
		Duplicate       bool              `json:"duplicate"`
		ExpectedFailure bool              `json:"expected_failure"`
		ExitCode        *int              `json:"exit_code"`
	}
	if err := json.Unmarshal(data, &report); err != nil || report.Selector != selector ||
		report.Collected != 1 || report.Matched != 1 || report.Duplicate || report.ExitCode == nil ||
		*report.ExitCode != exitCode {
		return "ERROR"
	}
	setup, call, teardown := report.Phases["setup"], report.Phases["call"], report.Phases["teardown"]
	switch {
	case teardown != "passed":
		return "ERROR"
	case exitCode == 0 && (setup == "skipped" || setup == "passed" && (call == "skipped" || call == "passed" && report.ExpectedFailure)):
		return "SKIPPED"
	case setup == "passed" && call == "failed" && exitCode == 1:
		return "FAILED"
	case setup == "passed" && call == "passed" && exitCode == 0:
		return "PASSED"
	default:
		return "ERROR"
	}
}
