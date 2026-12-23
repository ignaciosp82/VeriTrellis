package project

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func groupFixture(name string) VerificationPlan {
	return VerificationPlan{groupGo: true, Root: "repo", Revision: "head", Profile: name, Selector: "example.org/pkg::" + name, Approval: name,
		Command: []string{"go", "test", "-json", "-count=1", "-run", "^" + name + "$", "example.org/pkg"}, ResultFormat: "go-test-json", TimeoutSeconds: 30}
}

func TestGoGroupBoundaries(t *testing.T) {
	a, b := groupFixture("TestA"), groupFixture("TestB")
	for label, change := range map[string]func(*VerificationPlan){
		"package":     func(p *VerificationPlan) { p.Command[6] = "other"; p.Selector = "other::TestB" },
		"revision":    func(p *VerificationPlan) { p.Revision = "base" },
		"executable":  func(p *VerificationPlan) { p.ExecutableHash = "changed" },
		"flags":       func(p *VerificationPlan) { p.Command[3] = "-count=2" },
		"timeout":     func(p *VerificationPlan) { p.TimeoutSeconds++ },
		"environment": func(p *VerificationPlan) { p.environment = []string{"PATH=other"} },
		"platform":    func(p *VerificationPlan) { p.Platform = "linux" },
		"docker":      func(p *VerificationPlan) { p.Docker = &DockerPlan{Image: "id"} },
		"custom":      func(p *VerificationPlan) { p.groupGo = false },
		"subtest":     func(p *VerificationPlan) { *p = groupFixture("TestB/child") },
		"pattern":     func(p *VerificationPlan) { *p = groupFixture("TestB.*") },
		"oversized":   func(p *VerificationPlan) { *p = groupFixture("Test" + strings.Repeat("X", maxGoFilterBytes)) },
	} {
		plans := []VerificationPlan{a, b}
		plans[1].Command = slices.Clone(b.Command)
		change(&plans[1])
		GroupGoChecks(plans)
		if plans[0].goGroup != nil || plans[1].goGroup != nil {
			t.Errorf("grouped incompatible %s", label)
		}
	}
	plans := []VerificationPlan{b, a, a}
	GroupGoChecks(plans)
	if len(plans[0].GoSelectors()) != 2 || plans[0].Command[5] != "^(TestA|TestB)$" || a.Command[5] != "^TestA$" {
		t.Fatal(plans)
	}
	if regexp.MustCompile(plans[0].Command[5]).MatchString("TestAb") {
		t.Fatal("filter broadened")
	}
	for _, width := range []int{1, 100} {
		var many []VerificationPlan
		for i := 0; i < maxGoCases+3; i++ {
			many = append(many, groupFixture(fmt.Sprintf("Test%s%d", strings.Repeat("X", width), i)))
		}
		GroupGoChecks(many)
		for _, p := range many {
			if p.goGroup == nil || len(p.GoSelectors()) > maxGoCases || len(p.Command[5]) > maxGoFilterBytes || !regexp.MustCompile(p.Command[5]).MatchString(p.Profile) {
				t.Fatal(p.Profile)
			}
		}
	}
	plans = []VerificationPlan{a, b}
	for i := range plans {
		plans[i].Docker = &DockerPlan{Image: "pinned", Flags: []string{"--network=none"}}
	}
	GroupGoChecks(plans)
	if plans[0].goGroup == nil || !slices.Contains(plans[0].DisplayCommand(), "^(TestA|TestB)$") || !slices.Contains(plans[0].DisplayCommand(), "--network=none") {
		t.Fatal("invalid Docker group")
	}
	plans = []VerificationPlan{a, b}
	plans[0].Docker = &DockerPlan{Image: "first"}
	plans[1].Docker = &DockerPlan{Image: "second"}
	GroupGoChecks(plans)
	if plans[0].goGroup != nil {
		t.Fatal("grouped different images")
	}
}

func TestGoGroupEvidenceGuard(t *testing.T) {
	plans := []VerificationPlan{groupFixture("TestA"), groupFixture("TestB")}
	GroupGoChecks(plans)
	event := func(name, action string) string {
		return fmt.Sprintf("{\"Package\":\"example.org/pkg\",\"Test\":%q,\"Action\":%q}\n", name, action)
	}
	first := event("", "start") + event("TestA", "run") + event("TestA", "pass")
	second := event("TestB", "run") + event("TestB", "skip")
	end := event("", "pass")
	for _, tc := range []struct {
		data             string
		truncated, valid bool
	}{
		{first + second + end, false, true}, {end, false, false}, {first + second, false, false},
		{first + second + end, true, false}, {first + second + second + end, false, false}, {first + "!\n" + second + end, false, false},
	} {
		output := goTestOutput{truncated: tc.truncated}
		output.data.WriteString(tc.data)
		result := VerificationResult{Outcome: "PASSED"}
		result.readGoResults(plans[0], output)
		a, b := result.forCheck(plans[0]), result.forCheck(plans[1])
		if tc.valid && (a.Outcome != "PASSED" || b.Outcome != "SKIPPED") || !tc.valid && (a.Outcome != "ERROR" || b.Outcome != "ERROR") {
			t.Fatalf("outcomes %s %s for %+v", a.Outcome, b.Outcome, tc)
		}
	}
}

// t.Attr and future test2json actions describe a case without deciding it.
func TestGoGroupIgnoresInformationalEvents(t *testing.T) {
	plans := []VerificationPlan{groupFixture("TestA"), groupFixture("TestB")}
	GroupGoChecks(plans)
	var output goTestOutput
	for _, event := range [][2]string{{"", "start"}, {"TestA", "run"}, {"TestA", "attr"}, {"TestA", "artifacts"}, {"TestA", "pass"}, {"TestB", "run"}, {"TestB", "pass"}, {"", "pass"}} {
		fmt.Fprintf(&output, "{\"Package\":\"example.org/pkg\",\"Test\":%q,\"Action\":%q}\n", event[0], event[1])
	}
	result := VerificationResult{Outcome: "PASSED"}
	result.readGoResults(plans[0], output)
	for _, plan := range plans {
		if got := result.forCheck(plan).Outcome; got != "PASSED" {
			t.Errorf("%s: %s", plan.Selector, got)
		}
	}
}

// goGroupOutcomes evaluates a package stream written as "Test action" lines,
// where a line without a test is a package event and "!" is malformed output.
func goGroupOutcomes(process, stream string, names ...string) string {
	var plans []VerificationPlan
	for _, name := range names {
		plans = append(plans, groupFixture(name))
	}
	GroupGoChecks(plans)
	var output goTestOutput
	for line := range strings.SplitSeq(stream, ",") {
		if line == "!" {
			fmt.Fprintln(&output, line)
			continue
		}
		pkg, fields := "example.org/pkg", strings.Fields(line)
		if fields[0] == "other" {
			pkg, fields = "example.org/other", fields[1:]
		}
		test := ""
		if len(fields) == 2 {
			test = fields[0]
		}
		fmt.Fprintf(&output, "{\"Package\":%q,\"Test\":%q,\"Action\":%q}\n", pkg, test, fields[len(fields)-1])
	}
	result := VerificationResult{Outcome: process}
	result.readGoResults(plans[0], output)
	var outcomes []string
	for _, plan := range plans {
		outcomes = append(outcomes, result.forCheck(plan).Outcome)
	}
	return strings.Join(outcomes, " ")
}

func TestGoGroupMixedResults(t *testing.T) {
	for _, tc := range []struct{ name, process, stream, want string }{
		{"failure beside passes and skips", "FAILED", "start,TestA run,TestA pass,TestB run,TestB fail,TestC run,TestC skip,fail", "PASSED FAILED SKIPPED"},
		{"pass after a failure", "FAILED", "start,TestA run,TestA fail,TestB run,TestB pass,TestC run,TestC pass,fail", "FAILED PASSED PASSED"},
		{"parallel cases", "FAILED", "start,TestA run,TestA pause,TestB run,TestB pause,TestA cont,TestB cont,TestB fail,TestA pass,TestC run,TestC pass,fail", "PASSED FAILED PASSED"},
		{"skipped subtest", "PASSED", "start,TestA run,TestA/x run,TestA/x skip,TestA pass,TestB run,TestB pass,TestC run,TestC pass,pass", "PASSED PASSED PASSED"},
		{"failed subtest fails its parent", "FAILED", "start,TestA run,TestA/TestB run,TestA/TestB fail,TestA fail,TestB run,TestB pass,TestC run,TestC pass,fail", "FAILED PASSED PASSED"},
		{"subtest never stands for a case", "PASSED", "start,TestA run,TestA/TestB run,TestA/TestB pass,TestA pass,TestC run,TestC pass,pass", "PASSED ERROR PASSED"},
		{"unrelated package and case", "FAILED", "start,other TestB run,other TestB pass,TestBuyMore run,TestBuyMore pass,TestA run,TestA pass,TestB run,TestB fail,TestC run,TestC pass,fail", "PASSED FAILED PASSED"},
		{"panic stops later cases", "FAILED", "start,TestA run,TestA pass,TestB run,TestB fail,fail", "PASSED FAILED ERROR"},
	} {
		if got := goGroupOutcomes(tc.process, tc.stream, "TestA", "TestB", "TestC"); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestGoGroupUnsafeResults(t *testing.T) {
	for _, tc := range []struct{ name, process, stream, want string }{
		{"compilation error", "FAILED", "start,fail", "ERROR ERROR"},
		{"package failure without a failed case", "FAILED", "start,TestA run,TestA pass,TestB run,TestB pass,fail", "ERROR ERROR"},
		{"early exit", "FAILED", "start,TestA run,TestA pass,TestB run,fail", "ERROR ERROR"},
		{"failure of an unselected case", "FAILED", "start,TestA run,TestA pass,TestB run,TestB pass,TestC run,TestC fail,fail", "ERROR ERROR"},
		{"missing case", "PASSED", "start,TestA run,TestA pass,pass", "PASSED ERROR"},
		{"duplicate case", "FAILED", "start,TestA run,TestA pass,TestA run,TestA pass,TestB run,TestB fail,fail", "ERROR ERROR"},
		{"repeated result", "FAILED", "start,TestA run,TestA pass,TestA fail,TestB run,TestB fail,fail", "ERROR ERROR"},
		{"result without a start", "FAILED", "start,TestA pass,TestB run,TestB fail,fail", "ERROR ERROR"},
		{"malformed line", "FAILED", "start,TestA run,TestA pass,!,TestB run,TestB fail,fail", "ERROR ERROR"},
		{"unfinished package", "FAILED", "start,TestA run,TestA pass,TestB run,TestB fail", "ERROR ERROR"},
		{"events after the package", "FAILED", "start,TestA run,TestA pass,TestB run,TestB fail,fail,TestA run", "ERROR ERROR"},
		{"failed case in a passing process", "PASSED", "start,TestA run,TestA pass,TestB run,TestB fail,pass", "ERROR ERROR"},
		{"package and process disagree", "PASSED", "start,TestA run,TestA pass,TestB run,TestB fail,fail", "ERROR ERROR"},
		{"parent passes over a failed subtest", "FAILED", "start,TestA run,TestA/x run,TestA/x fail,TestA pass,TestB run,TestB fail,fail", "ERROR ERROR"},
		{"no exit status", "ERROR", "start,TestA run,TestA pass,TestB run,TestB pass,pass", "ERROR ERROR"},
	} {
		if got := goGroupOutcomes(tc.process, tc.stream, "TestA", "TestB"); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
	plans := []VerificationPlan{groupFixture("TestA"), groupFixture("TestB")}
	if plans[0].goOutputLimit() != 0 {
		t.Error("changed the limit of an isolated check")
	}
	GroupGoChecks(plans)
	if got := plans[0].goOutputLimit(); got != 8<<20 {
		t.Errorf("group output limit %d", got)
	}
	timeout := VerificationResult{Outcome: "TIMEOUT", goCases: map[string]string{plans[0].Selector: "PASSED"}}
	if got := timeout.forCheck(plans[0]).Outcome; got != "TIMEOUT" {
		t.Errorf("credited a case of a timed out process: %s", got)
	}
}
