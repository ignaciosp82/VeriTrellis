package project

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrationRollback(t *testing.T) {
	root := t.TempDir()
	location := filepath.Join(root, ConfigFile)
	write := func(text string) {
		if err := os.WriteFile(location, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func() string {
		data, err := os.ReadFile(location)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	broken := errors.New("cannot load")
	edit := mappingEdit{path: ConfigFile, before: []byte("old = 1\n"), after: []byte("new = 1\n")}

	write("old = 1\n")
	if err := edit.applyChecked(root, func() error { return broken }); !errors.Is(err, broken) || !strings.Contains(err.Error(), "was restored") || read() != "old = 1\n" {
		t.Errorf("rollback: %v, %q", err, read())
	}
	// A rollback must not discard what someone wrote in the meantime.
	if err := edit.applyChecked(root, func() error { write("other = 1\n"); return broken }); !errors.Is(err, broken) || !strings.Contains(err.Error(), "could not be restored") || read() != "other = 1\n" {
		t.Errorf("concurrent change: %v, %q", err, read())
	}
	write("old = 1\n")
	if err := edit.applyChecked(root, func() error { return nil }); err != nil || read() != "new = 1\n" {
		t.Errorf("apply: %v, %q", err, read())
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 {
		t.Errorf("temporary files remain: %v %v", entries, err)
	}
}

// Unusual layouts are kept or refused, never rewritten with a different meaning.
func TestMigrationLayouts(t *testing.T) {
	const pytest = "command = [\"python\"]\nresult_format = \"pytest\"\ntimeout_seconds = 30\n"
	one := "[profiles.\"view one\"] # first\nselector = \"tests/a.py::test_a\"\n" + pytest
	two := "[ profiles . two ]\nselector = 'tests/a.py::test_b[#1]'\ncommand = [\n  \"python\", # interpreter\n]\nresult_format = \"pytest\"\ntimeout_seconds = 30\n"
	for _, test := range []struct {
		name, text string
		groups     int
		want       []string
	}{
		{"quoted and multi-line", reusableLocal + one + "\n" + two + "\n[mcp]\nallow_mapping_proposals = true\n", 1,
			[]string{"# first\n\"view one\" = {", "# interpreter\ntwo = { selector = \"tests/a.py::test_b[#1]\"", "allow_mapping_proposals = true"}},
		{"dotted keys", reusableLocal + "[profiles]\na = {selector = \"tests/a.py::test_a\", command = [\"python\"], result_format = \"pytest\", timeout_seconds = 30}\nb = {selector = \"tests/a.py::test_b\", command = [\"python\"], result_format = \"pytest\", timeout_seconds = 30}\n", 0, nil},
		{"multi-line string", reusableLocal + strings.Replace(one, `"tests/a.py::test_a"`, `"""tests/a.py::test_a"""`, 1) + two, 0, nil},
		{"no final newline", reusableLocal + one + strings.TrimSuffix(two, "\n"), 1, []string{"[reusable_profiles.pytest-tests]"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			cmd := exec.Command("git", "init", "--quiet")
			cmd.Dir = root
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, output)
			}
			if err := os.WriteFile(filepath.Join(root, ConfigFile), []byte(test.text), 0o600); err != nil {
				t.Fatal(err)
			}
			plan, err := PlanProfileMigration(t.Context(), root, MigrationOptions{})
			if err != nil || len(plan.Groups) != test.groups {
				t.Fatalf("%v: %+v", err, plan)
			}
			for _, part := range test.want {
				if !strings.Contains(string(plan.edit.after), part) {
					t.Errorf("missing %q:\n%s", part, plan.edit.after)
				}
			}
		})
	}
}
