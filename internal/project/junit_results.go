package project

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strconv"
	"strings"
)

// Limits and locations of the JUnit XML reports of one execution.
const (
	junitReportVariable  = "VT_JUNIT_REPORT_DIR"
	junitDockerReportDir = "/tmp/vt-junit"
	junitReportLimit     = 16 << 20
	junitReportFiles     = 128
)

func validateJUnitProfile(profile verificationProfile) error {
	if !strings.Contains(profile.Selector, "::") || strings.HasSuffix(profile.Selector, "::") {
		return errors.New("JUnit XML selectors must use classname::name as written in the report, for example com.example.CartTest::appliesDiscount")
	}
	return nil
}

type junitCase struct {
	selector                        string
	failed, errored, skipped, flaky bool
	// instant is a case without any result element that took exactly 0.
	instant bool
}

// notRun reports whether the attributes of a case say that it did not run.
// GoogleTest and CTest write disabled tests this way, without a skipped element.
func notRun(attribute, value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "notrun", "disabled", "skipped", "pending", "todo", "untested", "ignored":
		return attribute == "status" || attribute == "result"
	case "suppressed":
		return attribute == "result"
	}
	return false
}

// junitSuite is an open suite: the number of tests that it declares, or -1, and
// the cases directly inside it.
type junitSuite struct {
	declared int
	cases    []int
}

// close withholds credit from cases that may not have run. jest-junit writes a
// test.todo like a passing case that took no time, but does not count it.
func (suite junitSuite) close(cases []junitCase) {
	if suite.declared < 0 || len(suite.cases) <= suite.declared {
		return
	}
	for _, i := range suite.cases {
		cases[i].flaky = cases[i].flaky || cases[i].instant
	}
}

// Failure kinds name the report element behind a FAILED JUnit case.
const (
	failureKindFailure = "failure"
	failureKindError   = "error"
)

// validFailureKind accepts an empty kind for any result and a JUnit element
// name only for a FAILED result.
func validFailureKind(result, kind string) bool {
	return kind == "" || result == "FAILED" && (kind == failureKindFailure || kind == failureKindError)
}

// ResultLabel shows a result with the JUnit element that failed it, such as
// "FAILED (error)". Results without a recorded element are shown unchanged.
func ResultLabel(result, failureKind string) string {
	if failureKind == "" {
		return result
	}
	return result + " (" + failureKind + ")"
}

// junitOutcome normalizes the selected test case from every report file.
// The selector must equal classname + "::" + name for exactly one case.
// For a FAILED case it also returns the element that failed it: "failure"
// when the report has a failure element, otherwise "error".
func junitOutcome(reports []reportFile, selector string, exitCode int) (string, string) {
	cases, err := junitCases(reports)
	if err != nil {
		return "ERROR", ""
	}
	var matches []junitCase
	for _, item := range cases {
		if item.selector == selector {
			matches = append(matches, item)
		}
	}
	if len(matches) != 1 {
		return "ERROR", ""
	}
	return matches[0].outcome(exitCode)
}

func (match junitCase) outcome(exitCode int) (string, string) {
	switch {
	case match.failed || match.errored:
		if match.skipped || exitCode == 0 {
			return "ERROR", ""
		}
		if match.failed {
			return "FAILED", failureKindFailure
		}
		return "FAILED", failureKindError
	case match.flaky:
		return "ERROR", ""
	case match.skipped:
		if exitCode != 0 {
			return "ERROR", ""
		}
		return "SKIPPED", ""
	case exitCode == 0:
		return "PASSED", ""
	default:
		return "ERROR", ""
	}
}

// junitCases lists every case of the reports in order.
func junitCases(reports []reportFile) ([]junitCase, error) {
	var all []junitCase
	for _, report := range reports {
		cases, err := parseJUnitReport(report.data)
		if err != nil {
			return nil, err
		}
		all = append(all, cases...)
	}
	return all, nil
}

func parseJUnitReport(data []byte) ([]junitCase, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true
	var (
		cases   []junitCase
		stack   []string
		suites  []junitSuite
		current *junitCase
		depth   int
		root    bool
	)
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch token := token.(type) {
		case xml.Directive:
			return nil, errors.New("JUnit XML reports must not declare a DTD")
		case xml.StartElement:
			name := token.Name.Local
			if len(stack) == 0 {
				if root || name != "testsuites" && name != "testsuite" {
					return nil, errors.New("JUnit XML reports start with testsuites or testsuite")
				}
				root = true
			}
			stack = append(stack, name)
			if name == "testsuite" && current == nil {
				suite := junitSuite{declared: -1}
				for _, attr := range token.Attr {
					if count, err := strconv.Atoi(strings.TrimSpace(attr.Value)); attr.Name.Local == "tests" && err == nil {
						suite.declared = count
					}
				}
				suites = append(suites, suite)
			}
			if current != nil && len(stack) == depth+1 {
				switch name {
				case "failure", "error", "skipped", "flakyFailure", "flakyError":
					current.instant = false
				}
				switch name {
				case "failure":
					current.failed = true
				case "error":
					current.errored = true
				case "skipped":
					current.skipped = true
				case "flakyFailure", "flakyError":
					current.flaky = true
				}
			}
			if name == "testcase" && current == nil && insideSuite(stack[:len(stack)-1]) {
				var classname, testname string
				current, depth = &junitCase{}, len(stack)
				for _, attr := range token.Attr {
					switch attr.Name.Local {
					case "classname":
						classname = strings.TrimSpace(attr.Value)
					case "name":
						testname = strings.TrimSpace(attr.Value)
					case "time":
						current.instant = attr.Value == "0"
					default:
						current.skipped = current.skipped || notRun(attr.Name.Local, attr.Value)
					}
				}
				current.selector = classname + "::" + testname
			}
		case xml.EndElement:
			switch {
			case current != nil && len(stack) == depth:
				if len(suites) > 0 {
					suite := &suites[len(suites)-1]
					suite.cases = append(suite.cases, len(cases))
				}
				cases = append(cases, *current)
				current = nil
			case current == nil && token.Name.Local == "testsuite":
				suites[len(suites)-1].close(cases)
				suites = suites[:len(suites)-1]
			}
			stack = stack[:len(stack)-1]
		}
	}
	if !root {
		return nil, errors.New("empty JUnit XML report")
	}
	return cases, nil
}

func insideSuite(stack []string) bool {
	if len(stack) == 0 {
		return false
	}
	for _, name := range stack {
		if name != "testsuites" && name != "testsuite" {
			return false
		}
	}
	return true
}
