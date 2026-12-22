package project

import (
	"slices"
	"strings"
	"testing"
)

// TestPythonTests names the tests that pytest --collect-only lists for the same files.
func TestPythonTests(t *testing.T) {
	for name, test := range map[string]struct {
		source string
		want   []string
	}{
		"multi-line string": {
			"class TestA:\n    def test_a(self):\n        x = \"\"\"\nhello\ndef test_fake(): pass\n\"\"\"\n    def test_b(self): pass\n",
			[]string{"TestA::test_a", "TestA::test_b"},
		},
		"module docstring": {
			"'''\ndef test_doc(): pass\nclass TestDoc:\n    def test_z(self): pass\n'''\ndef test_real(): pass\n",
			[]string{"test_real"},
		},
		"nested class": {
			"class TestA:\n    class Meta:\n        def test_no(self): pass\n    class TestB:\n        def test_inner(self): pass\n    def test_x(self): pass\n",
			[]string{"TestA::TestB::test_inner", "TestA::test_x"},
		},
		"nested function": {
			"class TestC:\n    def helper(self):\n        def test_no(): pass\n    def test_y(self): pass\n",
			[]string{"TestC::test_y"},
		},
		"condition": {
			"if True:\n    def test_c(): pass\n    class TestQ:\n        def test_q(self): pass\n",
			[]string{"test_c", "TestQ::test_q"},
		},
		"continued lines": {
			"class TestA:\n    def test_a(self,\nx=1\n): pass\n    def test_b(self): pass\nY = 'a\\\ndef test_no(): pass\\\n'\ndef test_z(): pass\n",
			[]string{"TestA::test_a", "TestA::test_b", "test_z"},
		},
		"quotes and comments": {
			"class TestA:\n    x = '''it''' # don't \"\"\"\n    def test_a(self): pass\n# (\n    y = r'\\\\'\n    def test_b(self): pass\n",
			[]string{"TestA::test_a", "TestA::test_b"},
		},
		"unittest": {
			"import unittest\nclass OrderChecks(unittest.TestCase):\n    def test_u(self): pass\nclass Plain:\n    def test_no(self): pass\n",
			[]string{"OrderChecks::test_u"},
		},
		"names": {
			"\ufeffasync def test_ñandú(): pass\nclass TestA:\n\t@staticmethod\n\tdef test_s(): pass\ndef test(): pass\ndef test(): pass\n",
			[]string{"test_ñandú", "TestA::test_s", "test"},
		},
	} {
		for _, ending := range []string{"\n", "\r\n"} {
			var got []string
			for _, item := range pythonTests([]byte(strings.ReplaceAll(test.source, "\n", ending))) {
				got = append(got, item.name)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("%s (%q): got %q, want %q", name, ending, got, test.want)
			}
		}
	}

	tests := pythonTests([]byte("def test_a():\n    first\n\ndef test_b():\n    second\n"))
	if len(tests) != 2 || !strings.Contains(tests[0].body, "first") || strings.Contains(tests[0].body, "test_b") || !strings.Contains(tests[1].body, "second") {
		t.Fatalf("unexpected bodies: %+v", tests)
	}
}
