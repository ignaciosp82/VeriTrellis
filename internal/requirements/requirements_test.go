package requirements

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const bom = "\uFEFF"

func writeSource(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func summary(items []Requirement) string {
	var out strings.Builder
	for _, item := range items {
		out.WriteString(item.ExternalID + "|" + item.Title + "\n")
		for _, criterion := range item.Criteria {
			out.WriteString("  " + criterion.ExternalID + "|" + criterion.Title + "\n")
		}
	}
	return out.String()
}

func TestByteOrderMarkIsIgnored(t *testing.T) {
	const kit = "# Feature Specification: Views\n\n## Requirements\n\n### Functional Requirements\n\n- **FR-001**: Keep views.\n"
	const zee = "# SYSTEM SPECIFICATION OVERVIEW\n\n## DIMENSION: WHAT\n\n## Your Description\n\nReaders keep views.\n\n- AC-001: Views survive a restart.\n"
	const story = "# Restore a view\n\n## Requirements\n\n- R1 (FR1) — Open the saved view.\n"
	for name, test := range map[string]struct {
		source, content, want string
		read                  func(path, source string) ([]Requirement, error)
	}{
		"spec kit": {"specs/001-views/spec.md", kit, "specs/001-views/spec.md#FR-001|Keep views.\n", func(path, source string) ([]Requirement, error) {
			items, recognized, err := ReadSpecKit(path, source)
			if !recognized {
				t.Error("Spec Kit document not recognized")
			}
			return items, err
		}},
		"zeespec": {"AGENTS.md", zee, "AGENTS.md#what|WHAT\n  AC-001|Views survive a restart.\n", func(path, source string) ([]Requirement, error) {
			items, recognized, err := ReadZeeSpec(path, source)
			if !recognized {
				t.Error("ZeeSpec export not recognized")
			}
			return items, err
		}},
		"bmad story": {"_bmad-output/story-restore.md", story, "_bmad-output/story-restore.md#story|Restore a view\n  R1|Open the saved view.\n", ReadBMAD},
		"openspec":   {"openspec/specs/views/spec.md", "## Requirements\n\n### Requirement: Keep views\n\n#### Scenario: Restart\n", "|Keep views\n  |Restart\n", ReadOpenSpec},
	} {
		t.Run(name, func(t *testing.T) {
			items, err := test.read(writeSource(t, test.source, bom+test.content), test.source)
			if err != nil {
				t.Fatal(err)
			}
			if got := summary(items); got != test.want {
				t.Fatalf("unexpected requirements with a byte order mark:\n%s\nwant:\n%s", got, test.want)
			}
		})
	}
}

func TestSpecKitItemVariants(t *testing.T) {
	const source = "specs/001-x/spec.md"
	const content = "# Feature Specification: X\n\n## User Scenarios & Testing\n\n### User Story 1: Log in\n\n**Acceptance Scenarios**:\n\n1. It works\n\n" +
		"## Requirements\n\n### Functional Requirements\n\n- **FR-001**: First.\n- **FR-001a** - Added later.\n\n### Sessions\n\n- **FR-002**: Second.\n\n### Key Entities\n\n- **User**: A person.\n"
	items, recognized, err := ReadSpecKit(writeSource(t, source, content), source)
	if err != nil || !recognized {
		t.Fatalf("recognized %v, %v", recognized, err)
	}
	const want = source + "#story-1|Log in\n  scenario-1|It works\n" + source + "#FR-001|First.\n" + source + "#FR-001a|Added later.\n" + source + "#FR-002|Second.\n"
	if got := summary(items); got != want {
		t.Fatalf("unexpected requirements:\n%s\nwant:\n%s", got, want)
	}
}

func TestSpecKitGroupsSuccessOutcomes(t *testing.T) {
	const source = "specs/001-views/spec.md"
	path := writeSource(t, source, `# Feature Specification: Views

## Requirements

### Functional Requirements

- **FR-001**: Keep views.

## Success Criteria

### Measurable Outcomes

- **SC-001**: Views load in one second.

### Business Outcomes

- **SC-002**: Fewer support tickets.
`)
	items, _, err := ReadSpecKit(path, source)
	if err != nil {
		t.Fatal(err)
	}
	want := source + "#FR-001|Keep views.\n" + source + "#success-criteria|Success Criteria\n  SC-001|Views load in one second.\n  SC-002|Fewer support tickets.\n"
	if got := summary(items); got != want {
		t.Fatalf("unexpected success criteria:\n%s\nwant:\n%s", got, want)
	}
	if body := items[1].Criteria[0].Body; strings.Contains(body, "Business Outcomes") {
		t.Fatalf("subsection heading leaked into a criterion body: %q", body)
	}
}

func TestSpecTorqueIgnoresAcceptanceSubsections(t *testing.T) {
	const source = "specs/views/spec.md"
	path := writeSource(t, source, `# Views

Schema: spectorque-1

## Requirements

- FR-001: Keep views.

## Acceptance criteria

Given a stored view, reopening shows it.

### Notes

A note that explains the criteria.

| Case | Result |
| --- | --- |
| stored | shown |

- SC-002: Given no stored view, the default is shown.
`)
	items, recognized, err := ReadSpecTorqueMarkdown(path, source)
	if err != nil || !recognized {
		t.Fatalf("recognized=%v err=%v", recognized, err)
	}
	want := source + "#FR-001|Keep views.\n" + source + "#acceptance|Acceptance criteria\n" +
		"  scenario-1|Given a stored view, reopening shows it.\n  SC-002|Given no stored view, the default is shown.\n"
	if got := summary(items); got != want {
		t.Fatalf("unexpected acceptance criteria:\n%s\nwant:\n%s", got, want)
	}
}

func TestOpenSpecHeadingVariants(t *testing.T) {
	const skipped = `## Requirements
#### Requirement: One
It SHALL work.
###### Scenario: First
- **WHEN** requested
- **THEN** x
##### Scenario: Second
- **WHEN** requested
- **THEN** y
###### Detail
Notes
### Requirement: Two
It SHALL work.
##### Scenario: Third
- **WHEN** requested
- **THEN** z
#### Scenario: Fourth
- **WHEN** requested
- **THEN** w
`
	items, err := ReadOpenSpec(writeSource(t, "spec.md", skipped), "spec.md")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := summary(items), "|One\n  |First\n  |Second\n|Two\n  |Third\n  |Fourth\n"; got != want {
		t.Fatalf("skipped levels: %q, want %q", got, want)
	}
	if got := items[0].Criteria[1].Body; got != "- **WHEN** requested\n- **THEN** y\n###### Detail\nNotes" {
		t.Errorf("nested heading lost: %q", got)
	}

	read := func(section, requirement, scenario string) string {
		t.Helper()
		content := section + "\n\n" + requirement + "\n\nIt SHALL work.\n\n#### Scenario: First\n\n- x\n\n" + scenario + "\n\n- y\n"
		items, err := ReadOpenSpec(writeSource(t, "openspec/specs/a/spec.md", content), "openspec/specs/a/spec.md")
		if err != nil {
			t.Fatal(err)
		}
		return summary(items)
	}
	const section, requirement, scenario = "## Requirements", "### Requirement: One", "#### Scenario: Two"
	// OpenSpec 2.4.2 validates all of these and reads the same names.
	for _, test := range []struct{ section, requirement, scenario, title string }{
		{section, requirement, scenario, "Two"},
		{"## Requirements ##", "### Requirement: One ###", "#### Scenario: Two ####", "Two"},
		{"## requirements", "### requirement: One", "#### SCENARIO: Two", "Two"},
		{"##\tRequirements", "###\tRequirement: One", "####\u00a0Scenario: Two", "Two"},
		{section, "### One", scenario, "Two"},
		{section, requirement, "#### Two", "Two"},
		{section, requirement, "#### Scenario Outline: Two", "Scenario Outline: Two"},
		{section, requirement, "#### Scenario: Support C#", "Support C#"},
	} {
		if got, want := read(test.section, test.requirement, test.scenario), "|One\n  |First\n  |"+test.title+"\n"; got != want {
			t.Errorf("%q, %q, %q:\n%s\nwant:\n%s", test.section, test.requirement, test.scenario, got, want)
		}
	}
	for heading, want := range map[string]string{
		"### Notes":         "|One\n  |First\n",
		"##### Detail":      "|One\n  |First\n",
		"####No space":      "|One\n  |First\n",
		"#### Scenario:":    "|One\n  |First\n  |\n",
		"### Requirement: ": "|One\n  |First\n|\n",
	} {
		if got := read(section, requirement, heading); got != want {
			t.Errorf("%q:\n%s\nwant:\n%s", heading, got, want)
		}
	}
}

func TestInlineCodeDoesNotOpenACodeBlock(t *testing.T) {
	const content = "## Requirements\n\n### Requirement: Keep views\n\n```vt verify``` keeps them.\n\n#### Scenario: Restart\n\n~~~ `text`\n### Requirement: Example\n~~~\n\n### Requirement: Share views\n"
	items, err := ReadOpenSpec(writeSource(t, "spec.md", content), "spec.md")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := summary(items), "|Keep views\n  |Restart\n|Share views\n"; got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestOpenSpecStructure(t *testing.T) {
	const spec = "# Demo\n## Purpose\nPreserve scenario membership.\n## Requirements\n### Requirement: One\nIt SHALL work.\n#### Scenario: First\n- x\n    ## Example\n#### Scenario: Empty\n \t\n#### Scenario: Second\n- y\n"
	for name, sep := range map[string]string{"LF": "\n", "CR": "\r", "CRLF": "\r\n"} {
		t.Run(name, func(t *testing.T) {
			path := writeSource(t, "spec.md", bom+strings.ReplaceAll(spec, "\n", sep))
			items, err := ReadOpenSpec(path, "spec.md")
			if err != nil {
				t.Fatal(err)
			}
			if got := summary(items); got != "|One\n  |First\n  |Second\n" {
				t.Fatalf("unexpected import: %q", got)
			}
			c := items[0].Criteria
			if c[0].Body != "- x\n    ## Example" || c[0].Line != 7 || c[1].Line != 12 {
				t.Fatalf("source context changed: %+v", c)
			}
		})
	}
	for _, heading := range []string{"    ### Notes", "\t#### Sample", "    ## Example"} {
		text := strings.Replace(spec, "    ## Example", heading, 1)
		items, err := ReadOpenSpec(writeSource(t, "spec.md", text), "spec.md")
		if err != nil || summary(items) != "|One\n  |First\n  |Second\n" {
			t.Errorf("%q: %v, %v", heading, items, err)
		}
	}
}

func TestOpenSpecLineBoundary(t *testing.T) {
	// CR at the end of the scanner's initial 4096-byte buffer.
	for _, sep := range []string{"\r", "\r\n"} {
		text := strings.Repeat("x", 4095) + sep + "## Requirements\n### Requirement: R\n#### Scenario: S"
		items, err := ReadOpenSpec(writeSource(t, "spec.md", text), "spec.md")
		if err != nil || len(items) != 1 || items[0].Line != 3 || len(items[0].Criteria) != 1 || items[0].Criteria[0].Line != 4 {
			t.Fatalf("separator %q: %+v, %v", sep, items, err)
		}
	}
}

func TestNestedOpenSpecSections(t *testing.T) {
	const input = `# Display Specification
## Overview
### Purpose
Describe both outcomes of a display request.
### Requirements
#### Requirement: REQ-001 Display
The system SHALL display errors.
##### Scenario: REQ-001-01 Good
- **WHEN** valid
- **THEN** show the result
##### Scenario: REQ-001-02 Empty
##### Scenario: REQ-001-03 Bad
- **WHEN** invalid
- **THEN** show an error
### Notes
#### Requirement: REQ-002 Example
##### Scenario: REQ-002-01 Example
Not part of the requirements.
`
	const want = "REQ-001|Display\n  REQ-001-01|Good\n  REQ-001-03|Bad\n"
	for _, title := range []string{"Display Specification", "Requirements"} {
		doc := strings.Replace(input, "Display Specification", title, 1)
		items, err := ReadOpenSpec(writeSource(t, "spec.md", doc), "spec.md")
		if err != nil {
			t.Fatal(err)
		}
		if got := summary(items); got != want {
			t.Fatalf("title %q: got %q, want %q", title, got, want)
		}
	}
}
