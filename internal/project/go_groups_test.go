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
		{first + second + end, false, true}, {first + end, false, false}, {first + second, false, false},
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
