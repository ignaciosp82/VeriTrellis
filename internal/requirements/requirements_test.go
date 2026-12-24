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
