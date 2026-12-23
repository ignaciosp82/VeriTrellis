package project

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestLocalTestInventory finds the tests that a mapping can name and nothing else.
func TestLocalTestInventory(t *testing.T) {
	root := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":             "module example.com/app // main\n\ngo 1.27\n",
		"a_test.go":          "package app\n\nimport \"testing\"\n\nfunc TestRoot(t *testing.T) {}\nfunc Testlower(t *testing.T) {}\nfunc TestHelper() {}\nfunc TestMain(m *testing.M) {}\nfunc BenchmarkX(b *testing.B) {}\n",
		"in/b_test.go":       "package in_test\n\nimport \"testing\"\n\nfunc TestInner(t *testing.T) {}\n\n// func TestComment(t *testing.T) {}\n",
		"sub/go.mod":         "module example.com/sub\n",
		"sub/x/c_test.go":    "package x\n\nimport \"testing\"\n\nfunc TestNested(*testing.T) {}\n",
		"testdata/d_test.go": "package d\n\nimport \"testing\"\n\nfunc TestData(t *testing.T) {}\n",
		"broken_test.go":     "package app\n\nfunc TestBroken(t *testing.T) {\n",
		"tests/test_a.py":    "import pytest\n\ndef test_plain():\n    def test_inner():\n        pass\n\nasync def test_async(client):\n    pass\n\nclass TestCart(Base):\n    @pytest.mark.slow\n    def test_total(self):\n        def test_deep():\n            pass\n\n    def helper(self):\n        pass\n\nclass Other:\n    def test_no(self):\n        pass\n",
		"tests/helpers.py":   "def test_helper():\n    pass\n",
		"ignored/test_i.py":  "def test_ignored():\n    pass\n",
		".gitignore":         "ignored/\n",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("git", "init", "--quiet")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	cfg := configuration{Profiles: map[string]verificationProfile{
		"smoke": {Selector: "smoke"}, "root": {Selector: "example.com/app::TestRoot"},
	}}
	tests, err := testInventory(t.Context(), root, cfg)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, test := range tests {
		found = append(found, test.Selector+" < "+test.Source)
	}
	want := []string{
		"example.com/app/in::TestInner < in/b_test.go",
		"example.com/app::TestRoot < a_test.go",
		"example.com/sub/x::TestNested < sub/x/c_test.go",
		"smoke < profile smoke",
		"tests/test_a.py::TestCart::test_total < tests/test_a.py",
		"tests/test_a.py::test_async < tests/test_a.py",
		"tests/test_a.py::test_plain < tests/test_a.py",
	}
	if !slices.Equal(found, want) {
		t.Fatalf("unexpected inventory:\n%q\nwant:\n%q", found, want)
	}
	if index := slices.IndexFunc(tests, func(test localTest) bool { return test.Selector == "example.com/app::TestRoot" }); !slices.Equal(tests[index].Profiles, []string{"root"}) {
		t.Fatalf("unexpected profiles: %+v", tests[index])
	}
}

func TestInventoryWithoutRepository(t *testing.T) {
	_, err := projectFiles(context.Background(), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "run git init first") {
		t.Fatalf("unexpected error: %v", err)
	}
}
