package project

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// combinations calls visit with every choice of one value from each list.
func combinations(lists [][]string, visit func([]string)) {
	chosen := make([]string, len(lists))
	var choose func(int)
	choose = func(i int) {
		if i == len(lists) {
			visit(chosen)
			return
		}
		for _, value := range lists[i] {
			chosen[i] = value
			choose(i + 1)
		}
	}
	choose(0)
}

// The next tests try every combination of the signals that a runner gives about
// two checks, a and b, and state when a may pass. They also require that a
// failed command never leaves all its checks PASSED.

func TestGoGroupPassIsNeverHidden(t *testing.T) {
	cases := []string{"", "run", "pass", "fail", "skip"}
	passes := 0
	combinations([][]string{cases, cases, {"", "fail"}, {"", "pass", "fail"}, {"PASSED", "FAILED"}}, func(c []string) {
		a, b, subtest, pkg, process := c[0], c[1], c[2], c[3], c[4]
		var stream strings.Builder
		event := func(test, action string) {
			fmt.Fprintf(&stream, "{\"Package\":\"p\",\"Test\":%q,\"Action\":%q}\n", test, action)
		}
		event("", "start")
		for _, test := range [][2]string{{"TestA", a}, {"TestB", b}} {
			if test[1] == "" {
				continue
			}
			event(test[0], "run")
			if subtest != "" && test[0] == "TestB" {
				event("TestB/sub", subtest)
			}
			if test[1] != "run" {
				event(test[0], test[1])
			}
		}
		if pkg != "" {
			event("", pkg)
		}
		var output goTestOutput
		output.Write([]byte(stream.String()))
		got := output.groupOutcomes([]string{"p::TestA", "p::TestB"}, process)
		consistent := pkg == "pass" && process == "PASSED" && b != "fail" || pkg == "fail" && process == "FAILED" && b == "fail"
		hiddenSubtest := subtest != "" && (b == "pass" || b == "skip")
		want := a == "pass" && consistent && !hiddenSubtest
		if (got["p::TestA"].Outcome == "PASSED") != want {
			t.Errorf("%q: got %v, want a pass: %v", c, got, want)
		}
		if process == "FAILED" && got["p::TestA"].Outcome == "PASSED" && got["p::TestB"].Outcome == "PASSED" {
			t.Errorf("%q: a failed command passed every check", c)
		}
		if want {
			passes++
		}
	})
	if passes == 0 {
		t.Error("no combination passes")
	}
}

func TestPytestGroupPassIsNeverHidden(t *testing.T) {
	phases := []string{"", "passed", "failed", "skipped", "rerun"}
	flags := []string{"", "yes"}
	passes := 0
	combinations([][]string{phases, phases, phases, flags, flags, flags, {"0", "1", "2"}}, func(c []string) {
		setup, call, teardown, cleanup, duplicate, expected := c[0], c[1], c[2], c[3] != "", c[4] != "", c[5] != ""
		exit := int(c[6][0] - '0')
		ran := map[string]string{}
		for i, name := range []string{"setup", "call", "teardown"} {
			if c[i] != "" {
				ran[name] = c[i]
			}
		}
		failed := setup == "failed" || call == "failed" || teardown == "failed"
		clean := map[string]string{"setup": "passed", "call": "passed", "teardown": "passed"}
		data, err := json.Marshal(map[string]any{"exit_code": exit, "cases": map[string]any{
			"t.py::a": map[string]any{"matched": 1, "phases": clean},
			"t.py::b": map[string]any{"matched": 1, "phases": ran, "failed": failed, "cleanup_error": cleanup, "duplicate": duplicate, "expected_failure": expected},
		}})
		if err != nil {
			t.Fatal(err)
		}
		got := pytestGroupOutcomes(data, []string{"t.py::a", "t.py::b"}, exit)
		want := exit < 2 && failed == (exit == 1) && !cleanup && (len(ran) == 0 || teardown == "passed")
		if (got["t.py::a"].Outcome == "PASSED") != want {
			t.Errorf("%q: got %v, want a pass: %v", c, got, want)
		}
		if exit != 0 && got["t.py::a"].Outcome == "PASSED" && got["t.py::b"].Outcome == "PASSED" {
			t.Errorf("%q: a failed command passed every check", c)
		}
		if want {
			passes++
		}
	})
	if passes == 0 {
		t.Error("no combination passes")
	}
}

func TestJUnitGroupPassIsNeverHidden(t *testing.T) {
	states := []string{"", "<failure/>", "<error/>", "<skipped/>", "<flakyFailure/>", "<failure/><skipped/>", "missing"}
	passes := 0
	combinations([][]string{states, states, states, {"0", "1"}}, func(c []string) {
		var report strings.Builder
		report.WriteString("<testsuite>")
		failed := map[string]bool{}
		// No check selects the third case.
		for i, name := range []string{"a", "b", "other"} {
			if c[i] != "missing" {
				fmt.Fprintf(&report, `<testcase classname="t" name=%q>%s</testcase>`, name, c[i])
				failed[name] = strings.Contains(c[i], "<failure/>") || strings.Contains(c[i], "<error/>")
			}
		}
		report.WriteString("</testsuite>")
		exit := int(c[3][0] - '0')
		got := junitGroupOutcomes([]reportFile{{"r.xml", []byte(report.String())}}, []string{"t::a", "t::b"}, exit)
		want := c[0] == "" && !failed["other"] && failed["b"] == (exit == 1)
		if (got["t::a"].Outcome == "PASSED") != want {
			t.Errorf("%q: got %v, want a pass: %v", c, got, want)
		}
		if exit != 0 && got["t::a"].Outcome == "PASSED" && got["t::b"].Outcome == "PASSED" {
			t.Errorf("%q: a failed command passed every check", c)
		}
		if want {
			passes++
		}
	})
	if passes == 0 {
		t.Error("no combination passes")
	}
}
