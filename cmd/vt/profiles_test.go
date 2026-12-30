package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

type discovery struct {
	Candidates  []project.ProfileCandidate
	Unsupported []project.UnsupportedTests
	Blocked     string
	Diff        string
	Approval    string
	Applied     bool
}

func (p requestProject) discover(args ...string) discovery {
	p.t.Helper()
	var found discovery
	output := p.ok(append([]string{"profiles", "discover", "--format", "json"}, args...)...)
	if err := json.Unmarshal([]byte(output), &found); err != nil {
		p.t.Fatalf("%v: %s", err, output)
	}
	return found
}

func (found discovery) candidate(t *testing.T, name string) project.ProfileCandidate {
	t.Helper()
	index := slices.IndexFunc(found.Candidates, func(item project.ProfileCandidate) bool { return item.Name == name })
	if index < 0 {
		t.Fatalf("no candidate %q: %+v", name, found.Candidates)
	}
	return found.Candidates[index]
}

func (p requestProject) read(name string) string {
	p.t.Helper()
	data, err := os.ReadFile(filepath.Join(p.root, name))
	if err != nil {
		p.t.Fatal(err)
	}
	return string(data)
}

func goTestFile(pkg string, names ...string) string {
	text := "package " + pkg + "\n\nimport \"testing\"\n"
	for _, name := range names {
		text += "\nfunc " + name + "(t *testing.T) {}\n"
	}
	return text
}

// mixedProject has Go, Python and JavaScript tests and a second Go module.
func mixedProject(t *testing.T) requestProject {
	t.Helper()
	p := newRequestProject(t, "")
	p.write("go.mod", "module example.org/shop\n\ngo 1.27\n")
	p.write("shop_test.go", goTestFile("shop", "TestRoot"))
	p.write("cart/cart_test.go", goTestFile("cart", "TestAdd", "TestTotal"))
	p.write("cart/tax/tax_test.go", "//go:build integration\n\n"+goTestFile("tax", "TestRate"))
	p.write("tools/go.mod", "module example.org/shop/tools\n\ngo 1.27\n")
	p.write("tools/lint/lint_test.go", goTestFile("lint", "TestLint"))
	p.write("pyproject.toml", "[project]\nname = \"shop\"\n\n[dependency-groups]\ndev = [\"pytest>=9\"]\n")
	p.write("tests/unit/test_views.py", "def test_restore():\n    pass\n")
	p.write("tests/api/test_api.py", "class TestApi:\n    def test_get(self):\n        pass\n")
	p.write("package.json", `{"scripts": {"test": "node --test"}}`)
	p.commit("Add mixed tests")
	return p
}

func TestDiscoverMixedProject(t *testing.T) {
	p := mixedProject(t)
	found := p.discover()
	prefixes := map[string]string{}
	for _, item := range found.Candidates {
		prefixes[item.Name] = item.MatchPrefix
		if !item.Selected || len(item.Ambiguities) != 0 || len(item.Evidence) == 0 || item.Tests == 0 {
			t.Errorf("unexplained candidate: %+v", item)
		}
	}
	// The scope of the root module must leave out the module it does not run.
	want := map[string]string{"go-cart": "example.org/shop/cart::", "go-cart-2": "example.org/shop/cart/", "go-shop": "example.org/shop::", "python": "tests/"}
	if !maps.Equal(prefixes, want) {
		t.Fatalf("scopes: %v", prefixes)
	}
	if python := found.candidate(t, "python"); python.MatchPrefix != "tests/" || python.Tests != 2 || !slices.Equal(python.Evidence, []string{"pyproject.toml"}) || !slices.Equal(python.Command, []string{"python"}) {
		t.Errorf("python: %+v", python)
	}
	text := p.ok("profiles", "discover")
	for _, part := range []string{"Found in: go.mod", "build constraint, such as cart/tax/tax_test.go", "Not supported: tools/go.mod", "root go.work", "Not supported: package.json", "JUnit XML", "Approval: " + found.Approval} {
		if !strings.Contains(text, part) {
			t.Errorf("missing %q:\n%s", part, text)
		}
	}
	if again := p.ok("profiles", "discover"); again != text {
		t.Error("the proposal is not deterministic")
	}

	// The proposed groups run newly mapped tests of every language.
	p.ok("profiles", "discover", "--approve", found.Approval)
	p.write("mapping.yaml", "requirements:\n  - id: ORD-001\n    criteria:\n      - id: ORD-001-01\n        tests: [\"example.org/shop/cart/tax::TestRate\"]\n"+
		"      - id: ORD-001-02\n        tests: [\"tests/api/test_api.py::TestApi::test_get\"]\n")
	p.commit("Use discovered profiles")
	for criterion, command := range map[string]string{"ORD-001-01": "^TestRate$", "ORD-001-02": "tests/api/test_api.py::TestApi::test_get"} {
		check, _ := selectorPreview(t, p, "--requirement", "ORD-001", "--criterion", criterion)
		if !slices.Contains(check.Command, command) {
			t.Errorf("%s: %+v", criterion, check)
		}
	}

	// A workspace makes the second module runnable from the root.
	p.write("go.work", "go 1.27\n\nuse (\n\t. // root\n\t./tools\n)\n")
	found = p.discover()
	if len(found.Candidates) != 1 || found.Candidates[0].MatchPrefix != "example.org/shop/tools/" || !slices.Contains(found.Candidates[0].Evidence, "go.work") {
		t.Errorf("workspace: %+v", found.Candidates)
	}
}

func TestDiscoverAmbiguity(t *testing.T) {
	p := newRequestProject(t, "")
	p.write("tests/test_orders.py", "import unittest\n\nclass OrderTest(unittest.TestCase):\n    def test_total(self):\n        pass\n")
	p.commit("Add unittest")
	found := p.discover()
	if item := found.candidate(t, "python"); item.Selected || len(item.Ambiguities) != 1 || !strings.Contains(item.Ambiguities[0], "unittest") || found.Diff != "" || found.Approval != "" {
		t.Fatalf("unittest project: %+v", found)
	}
	if text := p.ok("profiles", "discover"); !strings.Contains(text, "Ambiguous:") || !strings.Contains(text, "--select python") || strings.Contains(text, "Approval:") {
		t.Error(text)
	}
	p.blocked("approval does not match", "profiles", "discover", "--approve", "guess")
	p.blocked("not a current candidate", "profiles", "discover", "--select", "python,ruby")
	p.blocked("not a current candidate", "profiles", "discover", "--select", "ruby", "--select", "python")
	chosen := p.discover("--select", "python")
	if !chosen.Candidates[0].Selected || !strings.Contains(chosen.Diff, "[reusable_profiles.python]") || chosen.Approval == "" {
		t.Errorf("explicit choice: %+v", chosen)
	}

	// Several Python projects may need different interpreters.
	p.write("requirements.txt", "pytest==9.0\n")
	p.write("services/api/pyproject.toml", "[tool.pytest.ini_options]\npython_files = \"check_*.py\"\n")
	p.write("services/api/tests/test_api.py", "def test_get():\n    pass\n")
	found = p.discover()
	api := found.candidate(t, "python-api")
	if api.MatchPrefix != "services/api/tests/" || len(api.Ambiguities) != 1 || !strings.Contains(strings.Join(api.Notes, " "), "collects") || len(found.candidate(t, "python").Ambiguities) != 1 {
		t.Errorf("two projects: %+v", found.Candidates)
	}

	// A mapped subtest is skipped today and would block batches inside a new scope.
	p = newRequestProject(t, "")
	p.write("go.mod", "module example.org/shop\n")
	p.write("cart/cart_test.go", goTestFile("cart", "TestAdd"))
	p.write("mapping.yaml", "requirements:\n  - id: ORD-001\n    criteria:\n      - id: ORD-001-01\n        tests: [accept, \"example.org/shop/cart::TestAdd/empty\"]\n")
	found = p.discover()
	if item := found.candidate(t, "go"); item.Selected || len(item.Ambiguities) != 1 || !strings.Contains(item.Ambiguities[0], "TestAdd/empty") {
		t.Errorf("mapped subtest: %+v", item)
	}
}

func TestDiscoverPreviewOnly(t *testing.T) {
	p := mixedProject(t)
	marker := filepath.Join(t.TempDir(), "ran")
	// Importing or running any of this would leave the marker.
	p.write("tests/unit/conftest.py", "open("+`r"`+marker+`"`+", 'w').close()\n")
	p.write("tests/unit/test_views.py", "open("+`r"`+marker+`"`+", 'w').close()\n\ndef test_restore():\n    pass\n")
	if runtime.GOOS != "windows" {
		bin := t.TempDir()
		for _, tool := range []string{"go", "python", "python3", "pytest", "pip", "npm", "node"} {
			if err := os.WriteFile(filepath.Join(bin, tool), []byte("#!/bin/sh\n: > '"+marker+"'\n"), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	files := func() map[string]string {
		result := map[string]string{}
		err := filepath.WalkDir(p.root, func(path string, entry os.DirEntry, err error) error {
			// Git can remove its background maintenance lock between
			// directory enumeration and ReadFile after the fixture commit.
			if path == filepath.Join(p.root, ".git", "objects", "maintenance.lock") {
				return nil
			}
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			result[path] = string(data)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	before := files()
	if found := p.discover(); found.Approval == "" || found.Applied {
		t.Fatalf("preview: %+v", found)
	}
	p.ok("profiles", "discover", "--select", "python")
	after := files()
	if len(before) != len(after) {
		t.Errorf("files: %d before, %d after", len(before), len(after))
	}
	for path, content := range before {
		if value, exists := after[path]; !exists || value != content {
			t.Errorf("preview changed %s", path)
		}
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Errorf("discovery ran project code or a tool: %v", err)
	}
}

func TestDiscoverApply(t *testing.T) {
	p := newRequestProject(t, `
# Keep: reviewed exception
[profiles.go]
selector = "example.org/shop/cart::TestSlow"
command = ["go", "test", "-json", "-count=1", "-tags=slow", "-run", "^TestSlow$", "./cart"]
result_format = "go-test-json"
timeout_seconds = 900

[reusable_profiles.unit]
match_prefix = "tests/unit/"
command = ["python"]
result_format = "pytest"
timeout_seconds = 30
`)
	p.write("go.mod", "module example.org/shop\n")
	p.write("cart/cart_test.go", goTestFile("cart", "TestAdd", "TestSlow"))
	p.write("tests/unit/test_a.py", "import pytest\n\ndef test_a():\n    pass\n")
	p.write("tests/api/test_b.py", "import pytest\n\ndef test_b():\n    pass\n")
	original := strings.ReplaceAll(strings.TrimRight(p.read("veritrellis.toml"), "\n"), "\n", "\r\n")
	p.write("veritrellis.toml", original)

	found := p.discover()
	// The profile named go exists, and tests/ would overlap the unit scope.
	if item := found.candidate(t, "go-2"); item.Tests != 1 || item.MatchPrefix != "example.org/shop/" {
		t.Errorf("go: %+v", item)
	}
	if item := found.candidate(t, "python"); item.MatchPrefix != "tests/api/" {
		t.Errorf("python: %+v", item)
	}
	p.write("veritrellis.toml", original+"\r\n# edited")
	p.blocked("approval does not match", "profiles", "discover", "--approve", found.Approval)
	p.write("veritrellis.toml", original)
	if !p.discover("--approve", found.Approval).Applied {
		t.Error("the approved proposal was not applied")
	}
	applied := p.read("veritrellis.toml")
	rest, kept := strings.CutPrefix(applied, original+"\r\n")
	if !kept || strings.Count(rest, "\n") != strings.Count(rest, "\r\n") || !strings.Contains(rest, "[reusable_profiles.go-2]") {
		t.Errorf("existing configuration changed:\n%s", applied)
	}
	// Repeating the preview or the approved command changes nothing.
	if again := p.discover(); len(again.Candidates) != 0 || again.Approval != "" || again.Diff != "" {
		t.Errorf("second discovery: %+v", again)
	}
	if out := p.ok("profiles", "discover", "--approve", found.Approval); !strings.Contains(out, "No new profiles") || p.read("veritrellis.toml") != applied {
		t.Errorf("repeated application: %s", out)
	}

	// Docker groups need the pinned image that the person chooses.
	p.blocked("docker", "profiles", "discover", "--image", "sha256:"+strings.Repeat("a", 64))
	image := "sha256:" + strings.Repeat("a", 64)
	p.write("veritrellis.toml", "[project]\nname = \"orders\"\n\n[security]\nexecution_mode = \"docker\"\n")
	if blocked := p.discover(); blocked.Approval != "" || !strings.Contains(blocked.Blocked, "--image") {
		t.Errorf("Docker without image: %+v", blocked)
	}
	p.blocked("--image", "profiles", "discover", "--image", "python:3.14")
	pinned := p.discover("--select", "go", "--image", image)
	p.ok("profiles", "discover", "--select", "go", "--image", image, "--approve", pinned.Approval)
	if text := p.read("veritrellis.toml"); !strings.Contains(text, image) || strings.Contains(text, "reusable_profiles.python") {
		t.Error(text)
	}

	// A layout that cannot be extended by appending is left alone.
	inline := "reusable_profiles = {unit = {match_prefix = \"other/\", command = [\"python\"], result_format = \"pytest\", timeout_seconds = 30}}\n\n[project]\nname = \"orders\"\n"
	p.write("veritrellis.toml", inline)
	p.blocked("layout", "profiles", "discover")
	if p.read("veritrellis.toml") != inline {
		t.Error("a rejected layout was edited")
	}
}
