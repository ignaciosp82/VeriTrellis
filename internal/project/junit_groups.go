package project

const maxJUnitCases = 256

// The command of a reusable JUnit XML profile is fixed. Its checks already run
// the same tests, so a group only reads more cases from one report.
var junitGroupRule = groupRule{
	maxCases: maxJUnitCases,
	command:  func(p VerificationPlan, _ []string) []string { return p.Command },
}

func (result *VerificationResult) readJUnitReports(plan VerificationPlan, reports []reportFile) {
	if plan.group == nil {
		result.Outcome, result.FailureKind = junitOutcome(reports, plan.Selector, *result.ExitCode)
		return
	}
	result.cases = junitGroupOutcomes(reports, plan.group.selectors, *result.ExitCode)
}

// junitGroupOutcomes decides each selected case by its own elements, as
// junitOutcome does, but lets a failed case explain the nonzero exit for the
// others. That case can be one that no check selected, because the fixed
// command may run more tests than the approved ones. Reports without a failed
// case and a nonzero exit, or the opposite, contradict each other and decide
// nothing.
func junitGroupOutcomes(reports []reportFile, selectors []string, exitCode int) map[string]caseResult {
	cases, err := junitCases(reports)
	if err != nil {
		return nil
	}
	failed := false
	bySelector := make(map[string][]junitCase, len(selectors))
	for _, item := range cases {
		failed = failed || item.failed || item.errored
		bySelector[item.selector] = append(bySelector[item.selector], item)
	}
	if failed != (exitCode != 0) {
		return nil
	}
	results := make(map[string]caseResult, len(selectors))
	for _, selector := range selectors {
		result := caseResult{Outcome: "ERROR"}
		if matches := bySelector[selector]; len(matches) == 1 {
			// The exit status is settled, so each case is judged as if it ran alone.
			exit := 0
			if matches[0].failed || matches[0].errored {
				exit = exitCode
			}
			result.Outcome, result.FailureKind = matches[0].outcome(exit)
		}
		results[selector] = result
	}
	return results
}
