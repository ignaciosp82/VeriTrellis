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

// Require a complete package stream and exactly one terminal event per
// selected top-level case. A process exit alone never verifies a case.
func (output *goTestOutput) groupOutcomes(selectors []string, process string) map[string]string {
	if output.truncated || len(selectors) == 0 {
		return nil
	}
	pkg, _, _ := strings.Cut(selectors[0], "::")
	cases := make(map[string]string, len(selectors))
	for _, s := range selectors {
		cases[s] = ""
	}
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
			case "output":
			default:
				return nil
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
			cases[key] = "running"
		case "pass", "skip", "fail":
			if state != "running" {
				return nil
			}
			switch event.Action {
			case "pass":
				// A failing process may reflect a package-level error.
				if process == "PASSED" {
					cases[key] = "PASSED"
				} else {
					cases[key] = "ERROR"
				}
			case "fail":
				if process != "FAILED" {
					return nil
				}
				cases[key] = "FAILED"
			case "skip":
				cases[key] = "SKIPPED"
			}
		case "output", "pause", "cont":
		default:
			return nil
		}
	}
	if scanner.Err() != nil || !complete {
		return nil
	}
	for _, state := range cases {
		if state == "" || state == "running" {
			return nil
		}
	}
	return cases
}
