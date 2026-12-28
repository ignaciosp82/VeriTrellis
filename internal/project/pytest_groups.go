package project

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
)

//go:embed pytest_group_bridge.py
var pytestGroupBridge string

const (
	maxPytestCases       = 64
	maxPytestBytes       = 16 << 10
	pytestGroupFileLimit = 1 << 20
)

// The nodes of one file share a process. Each one is an argument of its own.
var pytestGroupRule = groupRule{
	maxCases: maxPytestCases, maxBytes: maxPytestBytes,
	size: func(name string) int { return len(name) },
	command: func(p VerificationPlan, names []string) []string {
		return append([]string{p.Command[0], "-B", "-c", pytestGroupBridge}, names...)
	},
}

func pytestFamily(p VerificationPlan) (string, []string) {
	file, _, ok := strings.Cut(p.Selector, "::")
	if !ok || !slices.Equal(p.Command, []string{p.Command[0], "-B", "-c", pytestBridge, p.Selector}) {
		return "", nil
	}
	return p.Selector, []string{p.Command[0], file}
}

func (result *VerificationResult) readPytestFile(plan VerificationPlan, reportPath string) {
	if plan.group == nil {
		result.Outcome = pytestOutcome(reportPath, plan.Selector, *result.ExitCode)
		return
	}
	if data, err := readPytestFile(reportPath, pytestGroupFileLimit); err == nil {
		result.readPytestReport(plan, data)
	}
}

func (result *VerificationResult) readPytestReport(plan VerificationPlan, data []byte) {
	if plan.group == nil {
		result.Outcome = decodePytestOutcome(data, plan.Selector, *result.ExitCode)
		return
	}
	result.cases = pytestGroupOutcomes(data, plan.group.selectors, *result.ExitCode)
}

// pytestGroupOutcomes decides each selected node by its own phases. Pytest
// exits with 1 for failed tests and fixture errors alike, so at least one node
// must account for that status. Any other failing status, such as a collection
// error or an interruption, decides nothing.
func pytestGroupOutcomes(data []byte, selectors []string, exitCode int) map[string]caseResult {
	var report struct {
		ExitCode *int `json:"exit_code"`
		Cases    map[string]struct {
			Matched         int               `json:"matched"`
			Phases          map[string]string `json:"phases"`
			Duplicate       bool              `json:"duplicate"`
			Failed          bool              `json:"failed"`
			ExpectedFailure bool              `json:"expected_failure"`
			CleanupError    bool              `json:"cleanup_error"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &report); err != nil || report.ExitCode == nil || *report.ExitCode != exitCode ||
		exitCode != 0 && exitCode != 1 || len(report.Cases) != len(selectors) {
		return nil
	}
	failed, sharedTeardown := false, false
	for _, selector := range selectors {
		node, ok := report.Cases[selector]
		if !ok {
			return nil
		}
		failed = failed || node.Failed
		// An xfail mark reports an error of the shared cleanup as skipped.
		sharedTeardown = sharedTeardown || node.CleanupError || len(node.Phases) > 0 && node.Phases["teardown"] != "passed"
	}
	if failed != (exitCode == 1) {
		return nil
	}
	results := make(map[string]caseResult, len(selectors))
	for _, selector := range selectors {
		node := report.Cases[selector]
		setup, call := node.Phases["setup"], node.Phases["call"]
		outcome := "ERROR"
		switch {
		case node.Matched != 1 || node.Duplicate || node.Phases["teardown"] != "passed":
		case setup == "skipped", setup == "passed" && (call == "skipped" || call == "passed" && node.ExpectedFailure):
			outcome = "SKIPPED"
		case setup == "passed" && call == "failed":
			outcome = "FAILED"
		case setup == "passed" && call == "passed" && !sharedTeardown:
			// One test reports the cleanup error of a shared fixture, which would
			// also be an error for the others on their own.
			outcome = "PASSED"
		}
		results[selector] = caseResult{Outcome: outcome, missing: node.Matched == 0}
	}
	return results
}
