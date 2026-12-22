package project

import (
	"errors"
	"strings"
	"testing"
)

// TestMappingEdit adds links to every supported layout and changes nothing else.
func TestMappingEdit(t *testing.T) {
	head := "# Owners: checkout team\nrequirements:\n"
	for name, test := range map[string]struct{ before, after string }{
		"block list": {
			head + "  - id: R-1 # keep\n    criteria:\n      - id: C-1\n        tests:\n          - a::TestA # keep\n        files: [a.go]\n",
			head + "  - id: R-1 # keep\n    criteria:\n      - id: C-1\n        tests:\n          - a::TestA # keep\n          - \"new\"\n        files: [a.go]\n",
		},
		"flow list": {
			head + "  - id: R-1\n    criteria:\n      - id: C-1\n        tests: [\"a \\\" b\", 'it''s, x'  ] # keep\n",
			head + "  - id: R-1\n    criteria:\n      - id: C-1\n        tests: [\"a \\\" b\", 'it''s, x', \"new\"  ] # keep\n",
		},
		"plain flow list": {
			head + "  - id: R-1\n    criteria:\n      - {id: C-1, tests: [ñandú, b]}\n",
			head + "  - id: R-1\n    criteria:\n      - {id: C-1, tests: [ñandú, b, \"new\"]}\n",
		},
		"empty list": {
			head + "  - id: R-1\n    criteria:\n      - id: C-1\n        tests: []\n",
			head + "  - id: R-1\n    criteria:\n      - id: C-1\n        tests: [\"new\"]\n",
		},
		"no tests": {
			head + "  - id: R-1\n    criteria:\n      - id: C-1\n        files: [a.go]\n      - id: C-2\n",
			head + "  - id: R-1\n    criteria:\n      - id: C-1\n        files: [a.go]\n        tests: [\"new\"]\n      - id: C-2\n",
		},
		"empty key": {
			head + "  - id: R-1\n    criteria:\n      - id: C-1\n        tests: # none yet\n",
			head + "  - id: R-1\n    criteria:\n      - id: C-1\n        tests: # none yet\n          - \"new\"\n",
		},
		"new criterion": {
			head + "  - id: R-1\n    criteria:\n    - id: C-0\n      tests: [a]\n    # after\n  - id: R-2\n",
			head + "  - id: R-1\n    criteria:\n    - id: C-0\n      tests: [a]\n    - id: C-1\n      tests: [\"new\"]\n    # after\n  - id: R-2\n",
		},
		"no criteria": {
			head + "  - id: R-1\n    tests: [a]\n",
			head + "  - id: R-1\n    tests: [a]\n    criteria:\n      - id: C-1\n        tests: [\"new\"]\n",
		},
		"new requirement without final newline": {
			head + "  - id: R-0",
			head + "  - id: R-0\n  - id: R-1\n    criteria:\n      - id: C-1\n        tests: [\"new\"]\n",
		},
		"no requirements": {
			"requirements: []\n",
			"requirements:\n  - id: R-1\n    criteria:\n      - id: C-1\n        tests: [\"new\"]\n",
		},
		"after a multi-line flow list": {
			head + "  - id: R-1\n    criteria:\n      - id: C-0\n        tests: [\n          a, # keep\n\n        ]\n",
			head + "  - id: R-1\n    criteria:\n      - id: C-0\n        tests: [\n          a, # keep\n\n        ]\n      - id: C-1\n        tests: [\"new\"]\n",
		},
		"only tasks": {
			"tasks:\n  - id: T\n    title: Task\n",
			"tasks:\n  - id: T\n    title: Task\nrequirements:\n  - id: R-1\n    criteria:\n      - id: C-1\n        tests: [\"new\"]\n",
		},
	} {
		for _, ending := range []string{"\n", "\r\n"} {
			before, want := strings.ReplaceAll(test.before, "\n", ending), strings.ReplaceAll(test.after, "\n", ending)
			got, err := linkTest([]byte(before), "R-1", "C-1", "new")
			if err != nil || string(got) != want {
				t.Errorf("%s (%q): %v\n%s\nwant:\n%s", name, ending, err, got, want)
			}
		}
	}
	for name, before := range map[string]string{
		"flow document":           "{requirements: [{id: R-1, criteria: [{id: C-1}]}]}\n",
		"alias":                   head + "  - id: R-0\n    tests: &shared [a]\n  - id: R-1\n    criteria:\n      - id: C-1\n        tests: *shared\n",
		"multi-line value":        head + "  - id: R-1\n    criteria:\n      - id: C-1\n        files:\n          - |\n            a.go\n            b.go\n",
		"empty key after the end": "?",
	} {
		if got, err := linkTest([]byte(before), "R-1", "C-1", "new"); !errors.Is(err, errMappingLayout) {
			t.Errorf("%s: expected a refusal, got %v\n%s", name, err, got)
		}
	}

	edit := mappingEdit{path: "map.yaml", before: []byte("1\n2\n3\n4\n5\n6\n7\n8\n"), after: []byte("1\n2\n3\n4\nnew\n5\n6\n7\n8\n")}
	if got, want := edit.diff(), "--- a/map.yaml\n+++ b/map.yaml\n@@ -2,6 +2,7 @@\n 2\n 3\n 4\n+new\n 5\n 6\n 7\n"; got != want {
		t.Errorf("unexpected diff:\n%s", got)
	}
}
