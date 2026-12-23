package project

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/build/constraint"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// discoveredTimeout is the limit of a proposed group. Discovery runs nothing, so
// it cannot measure a better one.
const discoveredTimeout = 120

// ProfileCandidate is a reusable group that would run tests no profile covers.
type ProfileCandidate struct {
	Name           string   `json:"name"`
	MatchPrefix    string   `json:"match_prefix"`
	Command        []string `json:"command"`
	ResultFormat   string   `json:"result_format"`
	TimeoutSeconds int      `json:"timeout_seconds"`
	Image          string   `json:"image,omitempty"`
	// Tests counts the declared tests in the scope, and Example is one of them.
	Tests   int    `json:"tests"`
	Example string `json:"example"`
	// Evidence names the files that identify the runner.
	Evidence []string `json:"evidence"`
	Notes    []string `json:"notes"`
	// Ambiguities must be settled by a person: such a candidate is only
	// applied when it is selected by name.
	Ambiguities []string `json:"ambiguities"`
	Selected    bool     `json:"selected"`
}

// UnsupportedTests are tests that vt found but cannot propose a runner for.
type UnsupportedTests struct {
	Source string `json:"source"`
	Reason string `json:"reason"`
}

// ProfileDiscovery is a reviewed proposal of configuration groups.
type ProfileDiscovery struct {
	Candidates  []ProfileCandidate
	Unsupported []UnsupportedTests
	// Blocked explains why the selected candidates cannot be applied yet.
	Blocked string

	root string
	edit mappingEdit
}

// DiscoveryOptions narrow a proposal.
type DiscoveryOptions struct {
	// Select applies exactly these candidates, including ambiguous ones.
	Select []string
	// Image is the pinned image of the candidates in Docker mode.
	Image string
}

// Diff is the change of the configuration, or empty when there is none.
func (found ProfileDiscovery) Diff() string {
	if found.edit.after == nil {
		return ""
	}
	return found.edit.diff()
}

// Approval identifies the reviewed change, or is empty when there is none.
func (found ProfileDiscovery) Approval() string {
	if found.edit.after == nil {
		return ""
	}
	return fingerprint([]string{"profile-discovery", found.root, string(found.edit.before), string(found.edit.after)})
}

// Apply writes the reviewed change if nothing changed since the review.
func (found ProfileDiscovery) Apply(approval string) error {
	if found.Blocked != "" {
		return errors.New("BLOCKED: " + found.Blocked)
	}
	if approval == "" || approval != found.Approval() {
		return errors.New("BLOCKED: approval does not match the proposed profiles; review them again")
	}
	return found.edit.apply(found.root)
}

// projectConfiguration loads an initialized project without resolving profiles.
func projectConfiguration(root string) (string, configuration, []byte, error) {
	abs, err := filepath.Abs(root)
	if err == nil {
		root, err = filepath.EvalSymlinks(abs)
	}
	if err != nil {
		return "", configuration{}, nil, err
	}
	data, err := readProjectFile(root, ConfigFile)
	if errors.Is(err, os.ErrNotExist) {
		err = errors.New("initialize the project with vt init first")
	}
	if err != nil {
		return "", configuration{}, nil, err
	}
	cfg, err := parseConfiguration(data, filepath.Base(root))
	return root, cfg, data, err
}

// DiscoverProfiles proposes reusable groups for the declared tests that no
// profile covers. It reads project files, runs no project code or test tool
// and changes nothing.
func DiscoverProfiles(ctx context.Context, root string, options DiscoveryOptions) (ProfileDiscovery, error) {
	root, cfg, data, err := projectConfiguration(root)
	if err != nil {
		return ProfileDiscovery{}, err
	}
	docker := cfg.Security.ExecutionMode == "docker"
	if options.Image != "" && !docker {
		return ProfileDiscovery{}, errors.New("--image requires security.execution_mode = \"docker\"")
	}
	if options.Image != "" && !dockerImageID.MatchString(options.Image) {
		return ProfileDiscovery{}, errors.New("--image must be a complete local image ID such as sha256:<64 hexadecimal digits>")
	}
	scan, err := newProfileScan(ctx, root, cfg)
	if err != nil {
		return ProfileDiscovery{}, err
	}
	scan.goModules()
	scan.pythonProjects()
	scan.otherRunners()

	result := ProfileDiscovery{Candidates: scan.candidates, Unsupported: scan.unsupported, root: root}
	groups := map[string]reusableProfile{}
	for i := range result.Candidates {
		item := &result.Candidates[i]
		item.Selected = len(item.Ambiguities) == 0
		if len(options.Select) > 0 {
			item.Selected = slices.Contains(options.Select, item.Name)
		}
		if item.Selected {
			item.Image = options.Image
			groups[item.Name] = reusableProfile{MatchPrefix: item.MatchPrefix, Command: item.Command, ResultFormat: item.ResultFormat, TimeoutSeconds: item.TimeoutSeconds, Image: item.Image}
		}
	}
	for _, name := range options.Select {
		if !slices.ContainsFunc(result.Candidates, func(item ProfileCandidate) bool { return item.Name == name }) {
			return ProfileDiscovery{}, fmt.Errorf("%q is not a current candidate", name)
		}
	}
	if len(groups) == 0 {
		return result, nil
	}
	if docker && options.Image == "" {
		result.Blocked = "Docker execution needs a pinned image: pass --image <sha256 ID>, with --select when runners use different images"
		return result, nil
	}
	after, err := appendProfileGroups(data, groups)
	if err != nil {
		return ProfileDiscovery{}, err
	}
	next, err := parseConfiguration(after, cfg.Project.Name)
	if err == nil {
		err = next.resolveMappedProfiles(root)
	}
	if err != nil {
		return ProfileDiscovery{}, fmt.Errorf("the proposed configuration is not valid: %w", err)
	}
	result.edit = mappingEdit{path: ConfigFile, before: data, after: after}
	return result, nil
}

// profileScan holds what discovery reads from the project.
type profileScan struct {
	root  string
	cfg   configuration
	files []string
	// tests are the declared tests, and mapped the selectors that criteria name.
	tests  []localTest
	mapped map[string]bool
	names  map[string]bool

	explicit    map[string][]string
	candidates  []ProfileCandidate
	unsupported []UnsupportedTests
}

func newProfileScan(ctx context.Context, root string, cfg configuration) (*profileScan, error) {
	files, err := projectFiles(ctx, root)
	if err != nil {
		return nil, err
	}
	inventory, err := testInventory(ctx, root, cfg)
	if err != nil {
		return nil, err
	}
	mappings, err := loadMappings(root, cfg.Paths.Mappings)
	if err != nil {
		return nil, err
	}
	scan := &profileScan{root: root, cfg: cfg, files: files, mapped: map[string]bool{}, names: map[string]bool{},
		explicit: cfg.profilesBySelector(), candidates: []ProfileCandidate{}, unsupported: []UnsupportedTests{}}
	for _, test := range inventory {
		if !strings.HasPrefix(test.Source, "profile ") {
			scan.tests = append(scan.tests, test)
		}
	}
	for _, document := range mappings.documents {
		for _, requirement := range document.Requirements {
			for _, criterion := range requirement.Criteria {
				for _, selector := range criterion.Tests {
					scan.mapped[selector] = true
				}
			}
		}
	}
	for name := range cfg.Profiles {
		scan.names[name] = true
	}
	for name := range cfg.ReusableProfiles {
		scan.names[name] = true
	}
	return scan, nil
}

// covered reports whether the configuration already decides how a test runs.
func (scan *profileScan) covered(selector string) bool {
	if len(scan.explicit[selector]) > 0 {
		return true
	}
	for _, group := range scan.cfg.automatic {
		if strings.HasPrefix(selector, group.MatchPrefix) {
			return true
		}
	}
	return false
}

// profileUnit is a set of tests that one runner invocation style can run.
type profileUnit struct {
	name     string
	format   string
	command  []string
	evidence []string
	notes    []string
	// ambiguity explains a doubt about the whole unit.
	ambiguity string
	tests     []localTest
	own       map[string]bool
}

func (unit *profileUnit) index() {
	unit.own = make(map[string]bool, len(unit.tests))
	for _, test := range unit.tests {
		unit.own[test.Selector] = true
	}
}

// scopeFree reports whether a prefix matches only tests of the unit and does
// not overlap a configured scope.
func (scan *profileScan) scopeFree(prefix string, unit profileUnit) bool {
	for _, group := range scan.cfg.automatic {
		if strings.HasPrefix(group.MatchPrefix, prefix) {
			return false
		}
	}
	for _, test := range scan.tests {
		if strings.HasPrefix(test.Selector, prefix) && !unit.own[test.Selector] && len(scan.explicit[test.Selector]) == 0 {
			return false
		}
	}
	return true
}

// scopes finds the broadest free prefixes that cover the tests under a
// directory of selectors. Directories end in "/", and files or packages in "::".
func (scan *profileScan) scopes(dir string, unit profileUnit, allowDir bool) []string {
	direct, children := map[string]bool{}, map[string]bool{}
	for _, test := range unit.tests {
		location, _, _ := strings.Cut(test.Selector, "::")
		rest, ok := strings.CutPrefix(location, dir)
		if !ok {
			continue
		}
		if first, _, nested := strings.Cut(rest, "/"); nested {
			children[dir+first+"/"] = true
		} else {
			direct[location+"::"] = true
		}
	}
	if len(direct)+len(children) == 0 {
		return nil
	}
	// A single subdirectory describes the scope better than its parent.
	if narrow := unit.format == "pytest" && len(direct) == 0 && len(children) == 1; allowDir && !narrow && scan.scopeFree(dir, unit) {
		return []string{dir}
	}
	result := slices.Sorted(maps.Keys(direct))
	for _, child := range slices.Sorted(maps.Keys(children)) {
		result = append(result, scan.scopes(child, unit, true)...)
	}
	return result
}

// propose adds one candidate per scope of the unit.
func (scan *profileScan) propose(unit profileUnit, scopes []string) {
	for i, prefix := range scopes {
		name := unit.name
		// Only a scope that covers most of the unit keeps the plain name.
		if len(scopes) > 1 && (i > 0 || !strings.HasSuffix(prefix, "/")) {
			name += "-" + profileSlug(path.Base(strings.TrimRight(prefix, ":/")))
		}
		item := ProfileCandidate{Name: uniqueName(name, scan.names), MatchPrefix: prefix, Command: unit.command, ResultFormat: unit.format,
			TimeoutSeconds: discoveredTimeout, Evidence: unit.evidence, Notes: slices.Clone(unit.notes), Ambiguities: []string{}}
		if unit.ambiguity != "" {
			item.Ambiguities = append(item.Ambiguities, unit.ambiguity)
		}
		group := reusableProfile{MatchPrefix: prefix, Command: item.Command, ResultFormat: item.ResultFormat, TimeoutSeconds: item.TimeoutSeconds}
		if err := group.validateScope(); err != nil {
			scan.unsupported = append(scan.unsupported, UnsupportedTests{prefix, err.Error()})
			continue
		}
		sources := map[string]bool{}
		invalid := []string{}
		for _, test := range unit.tests {
			if !strings.HasPrefix(test.Selector, prefix) {
				continue
			}
			if _, err := group.commandFor(test.Selector, item.TimeoutSeconds); err != nil {
				invalid = append(invalid, test.Selector)
				continue
			}
			if item.Tests++; item.Tests == 1 {
				item.Example = test.Selector
			}
			sources[test.Source] = true
		}
		if item.Tests == 0 {
			scan.unsupported = append(scan.unsupported, UnsupportedTests{prefix, "the runner accepts none of its test names"})
			continue
		}
		if len(invalid) > 0 {
			item.Notes = append(item.Notes, fmt.Sprintf("%d tests need their own profile because of their name, such as %s", len(invalid), invalid[0]))
		}
		// A mapping that the group cannot run would block batches that skip it today.
		for _, selector := range slices.Sorted(maps.Keys(scan.mapped)) {
			if strings.HasPrefix(selector, prefix) && len(scan.explicit[selector]) == 0 {
				if _, err := group.commandFor(selector, item.TimeoutSeconds); err != nil {
					item.Ambiguities = append(item.Ambiguities, fmt.Sprintf("the mapped test %q cannot run in this scope and would block full verification until it has its own profile", selector))
				}
			}
		}
		if unit.format == "go-test-json" {
			if note := scan.constrained(sources); note != "" {
				item.Notes = append(item.Notes, note)
			}
		}
		scan.candidates = append(scan.candidates, item)
	}
}

// constrained explains tests that a plain go test may leave out.
func (scan *profileScan) constrained(sources map[string]bool) string {
	var found []string
	for _, name := range slices.Sorted(maps.Keys(sources)) {
		data, err := readProjectFile(scan.root, name)
		if err != nil {
			continue
		}
		for line := range strings.Lines(string(data)) {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "package ") {
				break
			}
			if constraint.IsGoBuild(line) {
				found = append(found, name)
				break
			}
		}
	}
	if len(found) == 0 {
		return ""
	}
	return fmt.Sprintf("%d test files have a build constraint, such as %s. A test that needs extra tags requires its own profile", len(found), found[0])
}

// nearest returns the closest directory at or above a file that is in the set.
func nearest(name string, dirs map[string]bool) (string, bool) {
	for dir := path.Dir(name); ; dir = path.Dir(dir) {
		if dirs[dir] {
			return dir, true
		}
		if dir == "." {
			return "", false
		}
	}
}

func (scan *profileScan) read(name string) string {
	data, err := readProjectFile(scan.root, name)
	if err != nil {
		return ""
	}
	return string(data)
}

// goModules proposes groups for the modules that go test can address from the
// project root: the root module, or the ones that a root go.work uses.
func (scan *profileScan) goModules() {
	modules := map[string]bool{}
	for _, name := range scan.files {
		if path.Base(name) == "go.mod" {
			modules[path.Dir(name)] = true
		}
	}
	usable, workspace := map[string]bool{".": true}, slices.Contains(scan.files, "go.work")
	if workspace {
		usable = goWorkUses(scan.read("go.work"))
	}
	orphan := ""
	for _, name := range scan.files {
		if strings.HasSuffix(name, "_test.go") && !ignoredGoPath(name) && orphan == "" {
			if _, ok := nearest(name, modules); !ok {
				orphan = name
			}
		}
	}
	if orphan != "" {
		scan.unsupported = append(scan.unsupported, UnsupportedTests{orphan, "Go tests need a go.mod in the project"})
	}
	byModule := map[string][]localTest{}
	for _, test := range scan.tests {
		if !strings.HasSuffix(test.Source, "_test.go") || scan.covered(test.Selector) {
			continue
		}
		if module, ok := nearest(test.Source, modules); ok {
			byModule[module] = append(byModule[module], test)
		}
	}
	names := map[string]string{}
	for module := range byModule {
		if usable[module] {
			names[module] = goPackagePath(scan.root, module, map[string]string{})
		}
	}
	for _, module := range slices.Sorted(maps.Keys(byModule)) {
		manifest := path.Join(module, "go.mod")
		if !usable[module] {
			reason := "go test runs from the project root, which is outside this module. Add the module to a root go.work, or write a standalone profile with go -C"
			if workspace {
				reason = "the root go.work does not use this module"
			}
			scan.unsupported = append(scan.unsupported, UnsupportedTests{manifest, reason})
			continue
		}
		unit := profileUnit{name: "go", format: "go-test-json", command: []string{"go"}, evidence: []string{manifest}, tests: byModule[module],
			notes: []string{"Each test runs in its own process. Set group_by_package = true if tests of a package can share one"}}
		unit.index()
		if workspace {
			unit.evidence = append(unit.evidence, "go.work")
		}
		if len(names) > 1 {
			unit.name = "go-" + profileSlug(path.Base(names[module]))
		}
		// The module prefix leaves out the package at its root, which has its own scope.
		scopes := scan.scopes(names[module]+"/", unit, true)
		rootScope := names[module] + "::"
		if slices.ContainsFunc(unit.tests, func(test localTest) bool { return strings.HasPrefix(test.Selector, rootScope) }) {
			scopes = append(scopes, rootScope)
		}
		scan.propose(unit, scopes)
	}
}

// goWorkUses lists the module directories of the use directives of a go.work.
func goWorkUses(text string) map[string]bool {
	dirs := map[string]bool{}
	block := false
	for line := range strings.Lines(text) {
		line, _, _ = strings.Cut(line, "//")
		fields := strings.Fields(line)
		switch {
		case len(fields) == 0:
			continue
		case block && fields[0] == ")":
			block = false
			continue
		case !block && fields[0] == "use" && len(fields) > 1 && fields[1] == "(":
			block = true
			continue
		case !block && fields[0] == "use(":
			block = true
			continue
		case !block && fields[0] == "use" && len(fields) > 1:
			fields = fields[1:]
		case !block:
			continue
		}
		dirs[path.Clean(strings.Trim(fields[0], "\"`"))] = true
	}
	return dirs
}

var (
	pythonManifests   = []string{"pyproject.toml", "pytest.ini", ".pytest.ini", "pytest.toml", ".pytest.toml", "setup.cfg", "tox.ini", "setup.py", "Pipfile"}
	pytestWord        = regexp.MustCompile(`(?m)^[^#\n]*\bpytest\b`)
	pytestImport      = regexp.MustCompile(`(?m)^\s*(import|from)\s+pytest\b`)
	pytestCollection  = regexp.MustCompile(`(?m)^[^#\n]*\bpython_(files|classes|functions)\s*=`)
	pythonRequirement = regexp.MustCompile(`^(.*[-_.])?requirements([-_.].*)?\.(txt|in)$`)
)

// pythonProjects proposes pytest groups for each directory with its own
// Python project files.
func (scan *profileScan) pythonProjects() {
	projects := map[string]bool{".": true}
	var manifests []string
	for _, name := range scan.files {
		base := path.Base(name)
		project := slices.Contains(pythonManifests, base)
		if project {
			projects[path.Dir(name)] = true
		}
		if project || base == "conftest.py" || pythonRequirement.MatchString(base) {
			manifests = append(manifests, name)
		}
	}
	byProject := map[string][]localTest{}
	for _, test := range scan.tests {
		if strings.HasSuffix(test.Source, ".py") && !scan.covered(test.Selector) {
			project, _ := nearest(test.Source, projects)
			byProject[project] = append(byProject[project], test)
		}
	}
	for _, project := range slices.Sorted(maps.Keys(byProject)) {
		unit := profileUnit{name: "python", format: "pytest", command: []string{"python"}, tests: byProject[project],
			notes: []string{"Runs the python on PATH, which needs pytest and the project's dependencies", "Each test runs in its own process. Set group_by_file = true if tests of a file can share one"}}
		unit.index()
		if project != "." {
			unit.name += "-" + profileSlug(path.Base(project))
		}
		if len(byProject) > 1 {
			unit.ambiguity = "the project has several Python projects, and one python may not have the dependencies of all of them"
		}
		custom := false
		for _, name := range manifests {
			// Files at the project directory, above it or next to its tests describe it.
			dir := path.Dir(name)
			above := dir == "." || dir == project || strings.HasPrefix(project+"/", dir+"/")
			if owner, _ := nearest(name, projects); !above && owner != project {
				continue
			}
			text := scan.read(name)
			if path.Base(name) == "conftest.py" || slices.Contains([]string{"pytest.ini", ".pytest.ini", "pytest.toml", ".pytest.toml"}, path.Base(name)) || pytestWord.MatchString(text) {
				unit.evidence = append(unit.evidence, name)
			}
			custom = custom || pytestCollection.MatchString(text)
		}
		if len(unit.evidence) == 0 {
			for _, test := range unit.tests {
				if pytestImport.MatchString(scan.read(test.Source)) {
					unit.evidence = append(unit.evidence, test.Source)
					break
				}
			}
		}
		if len(unit.evidence) == 0 {
			unit.evidence = []string{unit.tests[0].Source}
			unit.ambiguity = strings.TrimPrefix(unit.ambiguity+"; no project file mentions pytest, so these tests may use unittest or another runner", "; ")
		}
		if custom {
			unit.notes = append(unit.notes, "The project changes how pytest collects tests. This list follows the default names")
		}
		scan.propose(unit, scan.scopes("", unit, false))
	}
}

// otherRunners reports test tools whose command only the project can define.
func (scan *profileScan) otherRunners() {
	for _, profile := range scan.cfg.Profiles {
		if profile.ResultFormat == "junit-xml" {
			return
		}
	}
	for _, group := range scan.cfg.automatic {
		if group.ResultFormat == "junit-xml" {
			return
		}
	}
	const reason = " needs a command that writes JUnit XML. See the junit-xml recipes in the configuration guide"
	for _, name := range scan.files {
		if slices.ContainsFunc(strings.Split(name, "/"), func(part string) bool { return part == "testdata" || skipDiscoveryDirectory(part) }) {
			continue
		}
		base := path.Base(name)
		tool := ""
		switch framework := testFramework(strings.ToLower(base)); {
		case framework == "Jest" || framework == "Vitest" || framework == "Playwright":
			tool = framework
		case base == "package.json":
			var manifest struct{ Scripts map[string]string }
			if err := json.Unmarshal([]byte(scan.read(name)), &manifest); err == nil && manifest.Scripts["test"] != "" {
				tool = "The npm test script"
			}
		case base == "pom.xml":
			tool = "Maven"
		case base == "build.gradle" || base == "build.gradle.kts":
			tool = "Gradle"
		case base == "phpunit.xml" || base == "phpunit.xml.dist":
			tool = "PHPUnit"
		}
		if tool != "" {
			scan.unsupported = append(scan.unsupported, UnsupportedTests{name, tool + reason})
		}
	}
}

var slugSeparator = regexp.MustCompile(`[^a-z0-9]+`)

func profileSlug(text string) string {
	if slug := strings.Trim(slugSeparator.ReplaceAllString(strings.ToLower(text), "-"), "-"); slug != "" {
		return slug
	}
	return "tests"
}
