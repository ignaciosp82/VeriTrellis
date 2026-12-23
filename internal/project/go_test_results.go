package project

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
)

type goTestOutput struct {
	data      bytes.Buffer
	truncated bool
	limit     int
}

func (output *goTestOutput) Write(p []byte) (int, error) {
	limit := output.limit
	if limit == 0 {
		limit = 4 << 20
	}
	remaining := limit - output.data.Len()
	if len(p) > remaining {
		output.truncated = true
	}
	output.data.Write(p[:min(len(p), remaining)])
	return len(p), nil
}

func (output *goTestOutput) outcome(selector, processOutcome string) string {
	if output.truncated {
		return "ERROR"
	}
	pkg, test, _ := strings.Cut(selector, "::")
	scanner := bufio.NewScanner(bytes.NewReader(output.data.Bytes()))
	scanner.Buffer(make([]byte, 4096), 4<<20)
	result := "ERROR"
	for scanner.Scan() {
		var event struct{ Package, Test, Action string }
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return "ERROR"
		}
		if event.Package != pkg || event.Test != test {
			continue
		}
		switch event.Action {
		case "pass":
			if processOutcome == "PASSED" {
				result = "PASSED"
			}
		case "fail":
			return "FAILED"
		case "skip":
			result = "SKIPPED"
		}
	}
	if scanner.Err() != nil {
		return "ERROR"
	}
	return result
}

// goOutputLimit gives every case of a group the output allowance that it has
// when it runs alone, within a bound for the whole process.
func (plan VerificationPlan) goOutputLimit() int {
	if plan.goGroup == nil {
		return 0
	}
	return min(len(plan.goGroup.selectors)*(4<<20), 64<<20)
}

func (result *VerificationResult) readGoResults(plan VerificationPlan, output goTestOutput) {
	if plan.goGroup == nil {
		result.Outcome = output.outcome(plan.Selector, result.Outcome)
		return
	}
	result.goCases = output.groupOutcomes(plan.goGroup.selectors, result.Outcome)
}

func (result VerificationResult) forCheck(plan VerificationPlan) VerificationResult {
	if plan.goGroup != nil && result.Outcome != "TIMEOUT" {
		result.Outcome = result.goCases[plan.Selector]
		if result.Outcome == "" {
			result.Outcome = "ERROR"
		}
		result.goCases = nil
	}
	return result
}

// groupOutcomes reads the package stream once and decides each selected
// top-level case by its own events. A broken stream decides nothing: it was
// truncated, malformed, left the package unfinished, repeated a case or
// contradicts the process exit. Other actions, such as output or attr,
// describe a case without deciding it.
func (output *goTestOutput) groupOutcomes(selectors []string, process string) map[string]string {
	if output.truncated || len(selectors) == 0 {
		return nil
	}
	pkg, _, _ := strings.Cut(selectors[0], "::")
	cases := make(map[string]string, len(selectors))
	for _, s := range selectors {
		cases[s] = ""
	}
	failedSubtests := make(map[string]bool)
	scanner := bufio.NewScanner(bytes.NewReader(output.data.Bytes()))
	scanner.Buffer(make([]byte, 4096), 4<<20)
	started, complete := false, false
	for scanner.Scan() {
		var event struct{ Package, Test, Action string }
		if json.Unmarshal(scanner.Bytes(), &event) != nil || event.Action == "" {
			return nil
		}
		if event.Package != pkg {
			continue
		}
		if complete {
			return nil
		}
		if event.Test == "" {
			switch event.Action {
			case "start":
				if started {
					return nil
				}
				started = true
			case "pass", "fail":
				if !started || (event.Action == "pass") != (process == "PASSED") {
					return nil
				}
				complete = true
			}
			continue
		}
		if parent, _, subtest := strings.Cut(event.Test, "/"); subtest {
			if event.Action == "fail" {
				failedSubtests[pkg+"::"+parent] = true
			}
			continue
		}
		key := pkg + "::" + event.Test
		state, selected := cases[key]
		if !selected {
			continue
		}
		if !started {
			return nil
		}
		switch event.Action {
		case "run":
			if state != "" {
				return nil
			}
			cases[key] = goCaseRunning
		case "pass", "skip", "fail":
			if state != goCaseRunning {
				return nil
			}
			cases[key] = map[string]string{"pass": "PASSED", "skip": "SKIPPED", "fail": "FAILED"}[event.Action]
		}
	}
	if scanner.Err() != nil || !complete {
		return nil
	}
	return settleGoCases(cases, failedSubtests, process)
}

const goCaseRunning = "running"

// settleGoCases reconciles the case results of a complete stream with the
// process exit. A case that never ran or never finished is an error of its own.
// A failing process only leaves its passing cases credible when a selected case
// explains the failure. Otherwise the package itself failed, for example in
// TestMain or by exiting early.
func settleGoCases(cases map[string]string, failedSubtests map[string]bool, process string) map[string]string {
	explained := process == "PASSED"
	for key, state := range cases {
		if state == "FAILED" {
			if process == "PASSED" {
				return nil
			}
			explained = true
		} else if state != goCaseRunning && failedSubtests[key] {
			return nil // go test fails the parent of a failing subtest.
		}
	}
	for key, state := range cases {
		if state == "" || state == goCaseRunning || state == "PASSED" && !explained {
			cases[key] = "ERROR"
		}
	}
	return cases
}
