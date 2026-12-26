package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

const gateSpec = "## Requirements\n\n### Requirement: REQ-001 Login\n\n#### Scenario: SC-001 Accept a password\n"

func newGateProject(t *testing.T) everydayProject {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p := everydayProject{t, t.TempDir()}
	p.write("openspec/specs/auth/spec.md", gateSpec)
	p.write("mapping.yaml", "requirements:\n  - id: REQ-001\n    criteria:\n      - id: SC-001\n        tests: [login]\n")
	p.write(".gitignore", ".veritrellis/\n")
	p.write("gate.toml", "[quality_gates]\nminimum_verified_percentage = 100\nmaximum_regressions = 0\n")
	p.write("behavior.txt", "pass")
	p.write("veritrellis.toml", `[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true

[profiles.login]
selector = "login"
command = ['`+executable+`', "-test.run=^TestVerificationSubprocess$", "--", "from-file"]
timeout_seconds = 30
`)
	p.git("init", "--quiet")
	p.commit()
	p.ok("init")
	p.ok("requirements", "import", "--apply")
	p.verifyAll()
	return p
}

// Exercise main's process exit codes without building a second copy of vt.
func TestGateCommandProcess(t *testing.T) {
	if len(os.Args) > 3 && os.Args[2] == "--" && os.Args[3] == "gate" {
		os.Args = os.Args[2:]
		main()
	}
}

func TestGateCommand(t *testing.T) {
	p := newGateProject(t)
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"gate", "--base", "HEAD^", "--policy", filepath.Join(p.root, "gate.toml")}
	check := func(code int, wantErr error, result, observed, reason string) {
		t.Helper()
		text, err := p.vt(args...)
		if !errors.Is(err, wantErr) || !strings.HasPrefix(text, result+" ") ||
			!strings.Contains(text, "minimum_verified_percentage "+result+" observed="+observed+" threshold=100 "+reason) {
			t.Fatalf("gate: %v\n%s", err, text)
		}
		cmd := exec.CommandContext(t.Context(), executable, append([]string{"-test.run=^TestGateCommandProcess$", "--"}, args...)...)
		cmd.Dir = p.root
		output, err := cmd.Output()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != code {
			t.Fatalf("gate exit: %v, want %d\n%s", err, code, output)
		}
		if !strings.HasPrefix(string(output), text) {
			t.Fatalf("unexpected CLI output: %s, want %s", output, text)
		}
		data, err := p.vt(append(args, "--format", "json")...)
		var decision project.GateDecision
		if !errors.Is(err, wantErr) || json.Unmarshal([]byte(data), &decision) != nil ||
			decision.Result != result || len(decision.Rules) != 2 || !strings.HasPrefix(text, result+" "+decision.Revision+"\n") {
			t.Fatalf("gate JSON: %v\n%s", err, data)
		}
		minimum, maximum := decision.Rules[0], decision.Rules[1]
		if minimum.Name != "minimum_verified_percentage" || minimum.Threshold != 100 || minimum.Result != result || minimum.Reason != reason ||
			maximum.Name != "maximum_regressions" || maximum.Threshold != 0 || maximum.Result != result {
			t.Fatalf("unexpected rules: %s", data)
		}
		if code == 2 {
			if minimum.Observed != nil || maximum.Reason != "incomplete comparison for REQ-001 / SC-001" {
				t.Fatalf("missing evidence: %s", data)
			}
		} else if minimum.Observed == nil || *minimum.Observed != float64(100*(1-code)) ||
			maximum.Observed == nil || *maximum.Observed != float64(code) {
			t.Fatalf("wrong observations: %s", data)
		}
	}

	p.write("notes.txt", "candidate")
	p.commit()
	check(2, errGateIncomplete, "INDETERMINATE", "unknown", "incomplete requirement evidence")
	p.verifyAll()
	check(0, nil, "PASSED", "100", "")
	p.write("behavior.txt", "fail")
	p.commit()
	_, approval, _ := strings.Cut(p.ok("verify", "--all", "--dry-run"), "Approval: ")
	if out, err := p.vt("verify", "--all", "--approve", strings.TrimSpace(approval)); err == nil || !strings.Contains(out, "FAILED") {
		t.Fatalf("expected a recorded failure: %v\n%s", err, out)
	}
	check(1, errGateFailed, "FAILED", "0", "")
}

func TestReleaseHistoricalCriterion(t *testing.T) {
	p := newGateProject(t)
	p.git("tag", "base")
	p.write("openspec/specs/auth/spec.md", strings.Replace(gateSpec, "a password", "a valid password", 1))
	p.commit()
	p.ok("requirements", "import", "--apply")
	p.verifyAll()
	args := []string{"release", "verify", "--base", "base", "--format", "json"}
	var approved project.ReleaseAssessment
	data := p.ok(args...)
	if err := json.Unmarshal([]byte(data), &approved); err != nil || approved.Decision != project.ReleaseApproved || len(approved.ScopeChanges) != 1 {
		t.Fatalf("revised release: %v\n%s", err, data)
	}
	change := approved.ScopeChanges[0]
	if change.Requirement != "REQ-001" || change.Criterion != "SC-001" || change.State != "REVISED" ||
		change.Base == nil || change.Base.ID <= 0 || change.Base.Result != "PASSED" ||
		change.Head == nil || change.Head.ID <= change.Base.ID || change.Head.Result != "PASSED" {
		t.Fatalf("incorrect historical evidence: %s", data)
	}

	// The IDs still exist at the base but it has no definition at this path.
	p.git("mv", "openspec/specs/auth", "openspec/specs/moved")
	p.commit()
	p.ok("requirements", "import", "--apply")
	p.verifyAll()
	data, err := p.vt(args...)
	var incomplete project.ReleaseAssessment
	const reason = "incomplete comparison for REQ-001 / SC-001"
	if !errors.Is(err, errReleaseIncomplete) || json.Unmarshal([]byte(data), &incomplete) != nil ||
		incomplete.Decision != project.ReleaseIncomplete || len(incomplete.ScopeChanges) != 0 ||
		len(incomplete.Missing) != 0 || incomplete.Gate.Result != "INDETERMINATE" ||
		len(incomplete.Reasons) != 1 || !strings.Contains(incomplete.Reasons[0], reason) {
		t.Fatalf("missing historical definition: %v\n%s", err, data)
	}
	text, err := p.vt("gate", "--base", "base", "--policy", filepath.Join(p.root, "gate.toml"))
	if !errors.Is(err, errGateIncomplete) || !strings.Contains(text, "maximum_regressions INDETERMINATE observed=0 threshold=0 "+reason) {
		t.Fatalf("gate with missing historical definition: %v\n%s", err, text)
	}
}
