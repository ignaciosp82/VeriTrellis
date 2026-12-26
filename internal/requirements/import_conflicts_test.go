package requirements

import "testing"

func TestOpenSpecConflictHeadings(t *testing.T) {
	// Keep malformed labels and repeated IDs visible to the import planner,
	// even in complete specs where named scenarios without bodies are skipped.
	const source = "openspec/specs/login/spec.md"
	const body = "## Purpose\nLogin\n## Requirements\n### requirement: AUTH-001 Login\nIt SHALL check credentials.\n" +
		"#### Scenario: AUTH-001-01 Accept\n- **THEN** allow access\n" +
		"####\tsCeNaRiO: ###\n" +
		"#### AUTH-001-01 Deny ####\n- **THEN** block access\n"
	items, err := ReadOpenSpec(writeSource(t, source, body), source)
	if err != nil {
		t.Fatal(err)
	}
	const want = "AUTH-001|Login\n  AUTH-001-01|Accept\n  |\n  AUTH-001-01|Deny\n"
	if got := summary(items); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSpecKitRepeatedIDs(t *testing.T) {
	const source = "spec.md"
	const body = `# Feature Specification: Login
## User Scenarios & Testing
### User Story 1 – Login
**Acceptance Scenarios**:
1. Accept
1) Deny
## Requirements
### Functional Requirements
- **FR-001a**: Login
### Sessions
- FR-001a — Logout
`
	items, recognized, err := ReadSpecKit(writeSource(t, source, body), source)
	if err != nil || !recognized {
		t.Fatalf("recognized %v, %v", recognized, err)
	}
	const want = "spec.md#story-1|Login\n  scenario-1|Accept\n  scenario-1|Deny\nspec.md#FR-001a|Login\nspec.md#FR-001a|Logout\n"
	if got := summary(items); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
