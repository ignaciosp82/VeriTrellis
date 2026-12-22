package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	maxInventoryFiles = 20000
	maxInventoryTests = 50000
	maxTestFileBytes  = 1 << 20
)

// localTest is one test that a mapping can name: declared by a configured
// profile or found in the test sources of the worktree.
type localTest struct {
	Selector string
	// Source names the profile or the file that declares the test.
	Source string
	// Profiles run the selector. Without one, a mapping stays pending.
	Profiles []string
	// label is the text of the selector and its profiles, and body the source of the test.
	label, body string
}

// declaredTest is a test found in a source file.
type declaredTest struct{ name, body string }

// testInventory lists the tests of the worktree in selector order: the
// selectors of configured profiles, Go tests and pytest functions. It reads
// files that Git tracks or would add and runs no test framework.
func testInventory(ctx context.Context, root string, cfg configuration) ([]localTest, error) {
	profiles := map[string][]string{}
	texts := map[string]string{}
	for name, profile := range cfg.Profiles {
		if profile.Selector != "" {
			profiles[profile.Selector] = append(profiles[profile.Selector], name)
			texts[profile.Selector] += " " + name
		}
	}
	files, err := projectFiles(ctx, root)
	if err != nil {
		return nil, err
	}
	tests := []localTest{}
	seen := map[string]bool{}
	add := func(selector, source, body string) {
		if !seen[selector] {
			seen[selector] = true
			slices.Sort(profiles[selector])
			tests = append(tests, localTest{Selector: selector, Source: source, Profiles: profiles[selector], label: selector + texts[selector], body: body})
		}
	}
	modules := map[string]string{}
	for _, name := range files {
		base := path.Base(name)
		isGo := strings.HasSuffix(base, "_test.go")
		if !isGo && !(strings.HasSuffix(base, ".py") && (strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.py"))) {
			continue
		}
		data, err := readProjectFile(root, name)
		if err != nil {
			// A deleted, linked or oversized file declares no test that a mapping can use.
			continue
		}
		if isGo {
			pkg := ""
			if !ignoredGoPath(name) {
				pkg = goPackagePath(root, path.Dir(name), modules)
			}
			if pkg == "" {
				continue
			}
			for _, test := range goTests(data) {
				add(pkg+"::"+test.name, name, test.body)
			}
		} else {
			for _, test := range pythonTests(data) {
				add(name+"::"+test.name, name, test.body)
			}
		}
		if len(tests) > maxInventoryTests {
			return nil, fmt.Errorf("the project declares more than %d tests", maxInventoryTests)
		}
	}
	for selector, names := range profiles {
		add(selector, "profile "+slices.Min(names), "")
	}
	slices.SortFunc(tests, func(a, b localTest) int { return strings.Compare(a.Selector, b.Selector) })
	return tests, nil
}

// projectFiles lists the files that Git tracks or would add, without duplicates.
func projectFiles(ctx context.Context, root string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false",
		"ls-files", "--cached", "--others", "--exclude-standard", "-z")
	cmd.Dir, cmd.Env = root, gitReadEnvironment()
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list project files: %w", err)
	}
	files := strings.FieldsFunc(string(output), func(r rune) bool { return r == 0 })
	slices.Sort(files)
	files = slices.Compact(files)
	if len(files) > maxInventoryFiles {
		return nil, fmt.Errorf("the project has more than %d files", maxInventoryFiles)
	}
	return files, nil
}

// readProjectFile reads a bounded regular file without following links.
func readProjectFile(root, name string) ([]byte, error) {
	if !filepath.IsLocal(filepath.FromSlash(name)) {
		return nil, errors.New("file is outside the project")
	}
	location := root
	components := strings.Split(name, "/")
	for i, component := range components {
		location = filepath.Join(location, component)
		if err := checkLocation(location, i < len(components)-1); err != nil {
			return nil, err
		}
	}
	file, err := os.Open(location)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxTestFileBytes+1))
	if err == nil && len(data) > maxTestFileBytes {
		err = errors.New("file is too large")
	}
	return data, err
}

// ignoredGoPath reports whether the go command leaves a file out of ./... patterns.
func ignoredGoPath(name string) bool {
	return slices.ContainsFunc(strings.Split(name, "/"), func(part string) bool {
		return part == "testdata" || part == "vendor" || strings.HasPrefix(part, "_") || strings.HasPrefix(part, ".")
	})
}

var goModule = regexp.MustCompile(`(?m)^module\s+"?([^\s"]+)"?`)

// goPackagePath resolves a directory against its nearest go.mod.
func goPackagePath(root, dir string, modules map[string]string) string {
	if pkg, ok := modules[dir]; ok {
		return pkg
	}
	pkg := ""
	if data, err := readProjectFile(root, path.Join(dir, "go.mod")); err == nil {
		if match := goModule.FindSubmatch(data); match != nil {
			pkg = string(match[1])
		}
	} else if dir != "." {
		if parent := goPackagePath(root, path.Dir(dir), modules); parent != "" {
			pkg = parent + "/" + path.Base(dir)
		}
	}
	modules[dir] = pkg
	return pkg
}

// goTests lists the top-level tests of a file that go test would run.
func goTests(data []byte) []declaredTest {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "", data, parser.SkipObjectResolution|parser.ParseComments)
	if file == nil || err != nil {
		return nil
	}
	var tests []declaredTest
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv != nil || function.Type.TypeParams != nil || function.Type.Results != nil {
			continue
		}
		suffix, ok := strings.CutPrefix(function.Name.Name, "Test")
		if first, _ := utf8.DecodeRuneInString(suffix); !ok || suffix != "" && unicode.IsLower(first) {
			continue
		}
		params := function.Type.Params.List
		if len(params) != 1 || len(params[0].Names) > 1 {
			continue
		}
		pointer, ok := params[0].Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		if selector, ok := pointer.X.(*ast.SelectorExpr); ok && selector.Sel.Name == "T" {
			start := function.Pos()
			if function.Doc != nil {
				start = function.Doc.Pos()
			}
			tests = append(tests, declaredTest{function.Name.Name, string(data[set.PositionFor(start, false).Offset:set.PositionFor(function.End(), false).Offset])})
		}
	}
	return tests
}

var pythonTest = regexp.MustCompile(`^([ \t]*)(?:async[ \t]+)?def[ \t]+(test\w*)[ \t]*\(|^class[ \t]+(\w+)|^(\S)`)

// pythonTests lists the pytest functions and methods of Test classes by their
// default naming rules. It reads lines, not Python syntax.
func pythonTests(data []byte) []declaredTest {
	var tests []declaredTest
	class, indent := "", ""
	add := func(name string) {
		if !slices.ContainsFunc(tests, func(test declaredTest) bool { return test.name == name }) {
			tests = append(tests, declaredTest{name: name})
		}
	}
	start, offset := 0, 0
	closeTest := func() {
		if len(tests) != 0 && tests[len(tests)-1].body == "" {
			tests[len(tests)-1].body = string(data[start:offset])
		}
	}
	for line := range bytes.Lines(data) {
		match := pythonTest.FindSubmatch(line)
		switch {
		case match == nil:
		case len(match[2]) != 0:
			name := string(match[2])
			if len(match[1]) == 0 {
				closeTest()
				class, start = "", offset
				add(name)
			} else if class != "" && (indent == "" || indent == string(match[1])) {
				closeTest()
				indent, start = string(match[1]), offset
				add(class + "::" + name)
			}
		case strings.HasPrefix(string(match[3]), "Test"):
			closeTest()
			class, indent = string(match[3]), ""
		case len(match[3]) != 0, !strings.ContainsAny(string(match[4]), "#@)]}"):
			closeTest()
			class = ""
		}
		offset += len(line)
	}
	closeTest()
	return tests
}
