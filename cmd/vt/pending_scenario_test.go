package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

func TestPendingOpenSpecScenario(t *testing.T) {
	const spec = `# Authentication Specification

## Purpose

Control access.

## Requirements

### Requirement: AUTH-001 Login
The system SHALL validate passwords.

#### Scenario: AUTH-001-01 Valid password
- **WHEN** the password is valid
- **THEN** access is granted

    ## Example

#### Scenario: AUTH-001-02 Invalid password
- **WHEN** the password is invalid
- **THEN** access is denied
`
	const mapping = `requirements:
  - id: AUTH-001
    criteria:
      - id: AUTH-001-01
        tests: [login]
      - id: AUTH-001-02
        manual: true
`
	p := newEverydayProject(t, spec, mapping)
	policy := filepath.Join(t.TempDir(), "strict.toml")
	if err := os.WriteFile(policy, []byte("[quality_gates]\nminimum_verified_percentage = 100\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	check := func(requirement, second, decision string, wantErr error) {
		t.Helper()
		status := p.ok("status")
		for _, line := range []string{
			requirement + " AUTH-001 Login",
			"  VERIFIED AUTH-001-01 Valid password",
			"  " + second + " AUTH-001-02 Invalid password",
		} {
			if !strings.Contains(status, "\n"+line+"\n") {
				t.Fatalf("missing %q in status:\n%s", line, status)
			}
		}

		var report project.VerificationReport
		raw := p.ok("report", "--format", "json")
		if err := json.Unmarshal([]byte(raw), &report); err != nil || len(report.Requirements) != 1 {
			t.Fatalf("unexpected report: %v\n%s", err, raw)
		}
		item := report.Requirements[0]
		if item.ID != "AUTH-001" || item.State != requirement || len(item.Criteria) != 2 ||
			item.Criteria[0].ID != "AUTH-001-01" || item.Criteria[0].State != "VERIFIED" ||
			item.Criteria[1].ID != "AUTH-001-02" || item.Criteria[1].State != second {
			t.Fatalf("unexpected requirement: %+v", item)
		}

		out, err := p.vt("gate", "--policy", policy)
		if !errors.Is(err, wantErr) || !strings.HasPrefix(out, decision+" ") {
			t.Fatalf("want gate %s, got %v\n%s", decision, err, out)
		}
	}

	p.verifyAll()
	check("PARTIALLY_VERIFIED", "PENDING", "INDETERMINATE", errGateIncomplete)
	p.ok("requirements", "import", "--apply")
	check("PARTIALLY_VERIFIED", "PENDING", "INDETERMINATE", errGateIncomplete)

	p.ok("evidence", "add-manual", "--requirement", "AUTH-001", "--criterion", "AUTH-001-02",
		"--author", "Reviewer", "--result", "passed", "--description", "Invalid password denied.")
	check("VERIFIED", "VERIFIED", "PASSED", nil)
	p.ok("requirements", "import", "--apply")
	check("VERIFIED", "VERIFIED", "PASSED", nil)
}
