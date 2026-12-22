package project

import (
	"slices"
	"testing"
)

func TestDockerJUnitReportPlaceholder(t *testing.T) {
	command := []string{"pytest", "--junitxml={report_dir}/pytest.xml", "tests"}
	plan := VerificationPlan{Command: command, ResultFormat: "junit-xml"}
	if got, want := dockerCommand(plan), []string{"pytest", "--junitxml=/tmp/vt-junit/pytest.xml", "tests"}; !slices.Equal(got, want) {
		t.Fatalf("junit-xml command %q, want %q", got, want)
	}
	if command[1] != "--junitxml={report_dir}/pytest.xml" {
		t.Fatalf("the approved command changed: %q", command)
	}
	plan.ResultFormat = mutationFormat
	if got := dockerCommand(plan)[1]; got != "--junitxml=/tmp/vt-report/pytest.xml" {
		t.Fatalf("mutation-json report path %q", got)
	}
	plan.ResultFormat = "exit-code"
	if got := dockerCommand(plan); !slices.Equal(got, command) {
		t.Fatalf("exit-code command %q, want it unchanged", got)
	}
}
