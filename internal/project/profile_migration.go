package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// MigratedCheck is a standalone profile that becomes a check of a group. It
// keeps its name and selector, so mappings and history still refer to it.
type MigratedCheck struct {
	Name           string `json:"name"`
	Selector       string `json:"selector"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	// Before and After are the declared commands. When they differ, evidence
	// recorded with the first one does not match the new plan.
	Before           []string `json:"before"`
	After            []string `json:"after"`
	ArgumentsChanged bool     `json:"arguments_changed"`
}

// MigratedGroup is a new reusable group with the settings its checks shared.
type MigratedGroup struct {
	Name           string          `json:"name"`
	Command        []string        `json:"command"`
	ResultFormat   string          `json:"result_format"`
	TimeoutSeconds int             `json:"timeout_seconds"`
	Image          string          `json:"image,omitempty"`
	Checks         []MigratedCheck `json:"checks"`
}

// KeptProfile is a standalone profile that stays as it is.
type KeptProfile struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// ProfileMigration is a reviewed rewrite of repeated standalone profiles.
type ProfileMigration struct {
	Groups []MigratedGroup
	Kept   []KeptProfile

	root    string
	edit    mappingEdit
	removed []bool
}

// MigrationOptions narrow a migration.
type MigrationOptions struct {
	// Keep names profiles that must stay standalone.
	Keep []string
	// ChangeArguments also migrates Go profiles that name their package by
	// directory. The group names it by import path, which changes the plan.
	ChangeArguments bool
}

// Approval identifies the reviewed change, or is empty when there is none.
func (plan ProfileMigration) Approval() string {
	if plan.edit.after == nil {
		return ""
	}
	return fingerprint([]string{"profile-migration", plan.root, string(plan.edit.before), string(plan.edit.after)})
}

// Diff shows the removed profiles and the added groups as separate hunks.
func (plan ProfileMigration) Diff() string {
	if plan.edit.after == nil {
		return ""
	}
	before := splitLines(plan.edit.before)
	added := splitLines(plan.edit.after)
	added = added[len(before)-count(plan.removed):]
	const context = 3
	shown := make([]bool, len(before))
	mark := func(at int) {
		for i := max(0, at-context); i < min(len(before), at+context+1); i++ {
			shown[i] = true
		}
	}
	for i, gone := range plan.removed {
		if gone {
			mark(i)
		}
	}
	for i := max(0, len(before)-context); i < len(before); i++ {
		shown[i] = true
	}
	var out strings.Builder
	fmt.Fprintf(&out, "--- a/%s\n+++ b/%s\n", plan.edit.path, plan.edit.path)
	line := func(prefix, text string) string { return prefix + strings.TrimRight(text, "\r\n") + "\n" }
	gone := 0
	for i := 0; i < len(before); {
		if !shown[i] {
			i++
			continue
		}
		from, dropped := i, 0
		var body strings.Builder
		for ; i < len(before) && shown[i]; i++ {
			if plan.removed[i] {
				dropped++
				body.WriteString(line("-", before[i]))
			} else {
				body.WriteString(line(" ", before[i]))
			}
		}
		size := i - from - dropped
		if i == len(before) {
			size += len(added)
			for _, text := range added {
				body.WriteString(line("+", text))
			}
		}
		fmt.Fprintf(&out, "@@ -%d,%d +%d,%d @@\n%s", from+1, i-from, from+1-gone, size, body.String())
		gone += dropped
	}
	return out.String()
}

func count(values []bool) int {
	total := 0
	for _, value := range values {
		if value {
			total++
		}
	}
	return total
}

// Apply writes the reviewed change and restores the previous file when the
// result does not load as the reviewed configuration.
func (plan ProfileMigration) Apply(approval string) error {
	if approval == "" || approval != plan.Approval() {
		return errors.New("BLOCKED: approval does not match the proposed migration; review it again")
	}
	return plan.edit.applyChecked(plan.root, func() error {
		data, err := readProjectFile(plan.root, plan.edit.path)
		if err != nil {
			return err
		}
		if !bytes.Equal(data, plan.edit.after) {
			return errors.New("the written file differs from the reviewed one")
		}
		_, _, err = loadConfiguration(filepath.Join(plan.root, plan.edit.path), filepath.Base(plan.root))
		return err
	})
}

// applyChecked applies the edit and undoes it if the check fails. It never
// overwrites a later change by someone else.
func (edit mappingEdit) applyChecked(root string, check func() error) error {
	if err := edit.apply(root); err != nil {
		return err
	}
	err := check()
	if err == nil {
		return nil
	}
	undo := mappingEdit{path: edit.path, before: edit.after, after: edit.before}
	if undoErr := undo.apply(root); undoErr != nil {
		return fmt.Errorf("%s was changed but the result is not valid: %w; it could not be restored: %w", edit.path, err, undoErr)
	}
	return fmt.Errorf("%s was restored: %w", edit.path, err)
}

// PlanProfileMigration finds standalone profiles that repeat the settings of
// others and that a reusable group runs in the same way. It changes nothing.
func PlanProfileMigration(ctx context.Context, root string, options MigrationOptions) (ProfileMigration, error) {
	root, cfg, data, err := projectConfiguration(root)
	if err != nil {
		return ProfileMigration{}, err
	}
	var raw struct {
		Profiles map[string]map[string]any `toml:"profiles"`
	}
	if err := toml.Unmarshal(data, &raw); err != nil {
		return ProfileMigration{}, err
	}
	for _, name := range options.Keep {
		if _, ok := raw.Profiles[name]; !ok {
			return ProfileMigration{}, fmt.Errorf("%q is not a standalone profile", name)
		}
	}
	files, err := projectFiles(ctx, root)
	if err != nil {
		return ProfileMigration{}, err
	}
	packages := newGoPackages(root, files)
	lines := splitLines(data)
	tables := profileTables(lines)

	result := ProfileMigration{Groups: []MigratedGroup{}, Kept: []KeptProfile{}, root: root}
	families := map[string][]MigratedCheck{}
	for _, name := range slices.Sorted(maps.Keys(raw.Profiles)) {
		reason := ""
		var check MigratedCheck
		if slices.Contains(options.Keep, name) {
			reason = "kept on request"
		} else if table, ok := tables[name]; !ok || table.multiline {
			reason = "its layout cannot be edited safely; move it by hand"
		} else {
			check, reason = migrateProfile(cfg, name, raw.Profiles[name], packages)
		}
		if reason == "" && check.ArgumentsChanged && !options.ChangeArguments {
			reason = "its package argument would change to an import path, so earlier evidence would not match. Include it with --change-arguments"
		}
		if reason != "" {
			result.Kept = append(result.Kept, KeptProfile{name, reason})
			continue
		}
		profile := cfg.Profiles[name]
		command := profile.Command
		if profile.ResultFormat == "go-test-json" {
			command = command[:1]
		}
		key := fingerprint([]any{profile.ResultFormat, command, profile.Image})
		families[key] = append(families[key], check)
	}

	taken := map[string]bool{}
	for name := range cfg.Profiles {
		taken[name] = true
	}
	for name := range cfg.ReusableProfiles {
		taken[name] = true
	}
	groups := map[string]reusableProfile{}
	result.removed = make([]bool, len(lines))
	// Families follow the name of their first check, so the plan is stable.
	for _, checks := range slices.SortedFunc(maps.Values(families), func(a, b []MigratedCheck) int { return strings.Compare(a[0].Name, b[0].Name) }) {
		if len(checks) == 1 {
			result.Kept = append(result.Kept, KeptProfile{checks[0].Name, "no other profile shares its settings"})
			continue
		}
		profile := cfg.Profiles[checks[0].Name]
		group := reusableProfile{Command: profile.Command, ResultFormat: profile.ResultFormat, TimeoutSeconds: commonTimeout(checks), Image: profile.Image, Checks: map[string]reusableCheck{}}
		base := map[string]string{"go-test-json": "go-tests", "pytest": "pytest-tests", "junit-xml": "junit-tests"}[profile.ResultFormat]
		if profile.ResultFormat == "go-test-json" {
			group.Command = profile.Command[:1]
		}
		for _, check := range checks {
			table := tables[check.Name]
			item := reusableCheck{Selector: check.Selector, comments: table.comments}
			if check.TimeoutSeconds != group.TimeoutSeconds {
				item.TimeoutSeconds = &check.TimeoutSeconds
			}
			group.Checks[check.Name] = item
			for i := table.start; i < table.end; i++ {
				result.removed[i] = true
			}
		}
		name := uniqueName(base, taken)
		groups[name] = group
		result.Groups = append(result.Groups, MigratedGroup{Name: name, Command: group.Command, ResultFormat: group.ResultFormat,
			TimeoutSeconds: group.TimeoutSeconds, Image: group.Image, Checks: checks})
	}
	slices.SortFunc(result.Kept, func(a, b KeptProfile) int { return strings.Compare(a.Name, b.Name) })
	if len(groups) == 0 {
		return result, nil
	}
	var rest strings.Builder
	for i, line := range lines {
		if !result.removed[i] {
			rest.WriteString(line)
		}
	}
	after, err := appendProfileGroups([]byte(rest.String()), groups)
	if err != nil {
		return ProfileMigration{}, err
	}
	if err := compareMigration(cfg, data, after, result.Groups); err != nil {
		return ProfileMigration{}, fmt.Errorf("the migration would change more than reviewed: %w", err)
	}
	result.edit = mappingEdit{path: ConfigFile, before: data, after: after}
	return result, nil
}

// migrateProfile checks that a group can express a profile and returns the
// reason when it cannot.
func migrateProfile(cfg configuration, name string, raw map[string]any, packages goPackages) (MigratedCheck, string) {
	profile := cfg.Profiles[name]
	if !slices.Contains([]string{"go-test-json", "pytest", "junit-xml"}, profile.ResultFormat) {
		format := profile.ResultFormat
		if format == "" {
			format = "exit-code"
		}
		return MigratedCheck{}, "reusable groups do not support " + format
	}
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		if !slices.Contains([]string{"selector", "command", "timeout_seconds", "result_format", "image"}, key) {
			return MigratedCheck{}, fmt.Sprintf("a group cannot hold its setting %q", key)
		}
	}
	if strings.TrimSpace(name) == "" || strings.HasPrefix(name, "-") {
		return MigratedCheck{}, "its name is not valid in a group"
	}
	if _, err := validateDeclaration(cfg, profile); err != nil {
		return MigratedCheck{}, err.Error()
	}
	group := reusableProfile{Command: profile.Command, ResultFormat: profile.ResultFormat, TimeoutSeconds: profile.TimeoutSeconds, Image: profile.Image}
	if profile.ResultFormat == "go-test-json" {
		group.Command = profile.Command[:1]
	}
	bound, err := group.bind(cfg, profile.Selector, profile.TimeoutSeconds)
	if err != nil {
		return MigratedCheck{}, err.Error()
	}
	check := MigratedCheck{Name: name, Selector: profile.Selector, TimeoutSeconds: profile.TimeoutSeconds, Before: profile.Command, After: bound.Command}
	if slices.Equal(profile.Command, bound.Command) {
		return check, ""
	}
	// Only the way to name the package may differ.
	last := len(bound.Command) - 1
	if len(profile.Command) != len(bound.Command) || !slices.Equal(profile.Command[:last], bound.Command[:last]) {
		return MigratedCheck{}, "its command has custom arguments"
	}
	if packages.importPath(profile.Command[last]) != bound.Command[last] {
		return MigratedCheck{}, fmt.Sprintf("its package argument %q is not the package of its selector", profile.Command[last])
	}
	check.ArgumentsChanged = true
	return check, ""
}

// goPackages resolves the package directories that go test can address from
// the project root.
type goPackages struct {
	root    string
	modules map[string]bool
	usable  map[string]bool
	known   map[string]string
}

func newGoPackages(root string, files []string) goPackages {
	packages := goPackages{root: root, modules: map[string]bool{}, usable: map[string]bool{".": true}, known: map[string]string{}}
	for _, name := range files {
		if path.Base(name) == "go.mod" {
			packages.modules[path.Dir(name)] = true
		}
	}
	if slices.Contains(files, "go.work") {
		data, _ := readProjectFile(root, "go.work")
		packages.usable = goWorkUses(string(data))
	}
	return packages
}

// importPath returns the import path of a ./directory argument, or nothing.
func (packages goPackages) importPath(argument string) string {
	if argument != "." && !strings.HasPrefix(argument, "./") || strings.Contains(argument, "...") || !filepath.IsLocal(filepath.FromSlash(argument)) {
		return ""
	}
	dir := path.Clean(argument)
	module, ok := nearest(path.Join(dir, "file"), packages.modules)
	if !ok || !packages.usable[module] {
		return ""
	}
	return goPackagePath(packages.root, dir, packages.known)
}

// commonTimeout returns the most frequent timeout, or the largest of several.
func commonTimeout(checks []MigratedCheck) int {
	uses := map[int]int{}
	for _, check := range checks {
		uses[check.TimeoutSeconds]++
	}
	best := 0
	for _, timeout := range slices.Sorted(maps.Keys(uses)) {
		if uses[timeout] >= uses[best] {
			best = timeout
		}
	}
	return best
}

// compareMigration checks that every profile resolves to the same plan apart
// from the reviewed package arguments, and that no other setting changed.
func compareMigration(before configuration, old, updated []byte, groups []MigratedGroup) error {
	after, err := parseConfiguration(updated, before.Project.Name)
	if err != nil {
		return err
	}
	want := maps.Clone(before.Profiles)
	for _, group := range groups {
		for _, check := range group.Checks {
			profile := want[check.Name]
			profile.Command = check.After
			want[check.Name] = profile
		}
	}
	if !reflect.DeepEqual(after.Profiles, want) {
		return errors.New("a profile resolves to a different plan")
	}
	var oldSettings, newSettings map[string]any
	if err := errors.Join(toml.Unmarshal(old, &oldSettings), toml.Unmarshal(updated, &newSettings)); err != nil {
		return err
	}
	for _, settings := range []map[string]any{oldSettings, newSettings} {
		profiles, _ := settings["profiles"].(map[string]any)
		reusable, _ := settings["reusable_profiles"].(map[string]any)
		for _, group := range groups {
			delete(reusable, group.Name)
			for _, check := range group.Checks {
				delete(profiles, check.Name)
			}
		}
		for _, key := range []string{"profiles", "reusable_profiles"} {
			if table, ok := settings[key].(map[string]any); ok && len(table) == 0 {
				delete(settings, key)
			}
		}
	}
	if !reflect.DeepEqual(oldSettings, newSettings) {
		return errors.New("another setting differs")
	}
	return nil
}

// profileTable is the text of a [profiles.name] table: the lines from start to
// end, with the comments directly above its header.
type profileTable struct {
	start, end int
	comments   []string
	multiline  bool
}

// profileTables locates the tables of standalone profiles. A wrong guess on an
// unusual layout is caught when the parsed configurations are compared.
func profileTables(lines []string) map[string]profileTable {
	type header struct {
		line, start int
		name        string
	}
	var headers []header
	for i, line := range lines {
		text := strings.TrimSpace(line)
		if !strings.HasPrefix(text, "[") {
			continue
		}
		var parsed map[string]any
		if toml.Unmarshal([]byte(text), &parsed) != nil {
			continue
		}
		start := i
		for start > 0 && strings.HasPrefix(strings.TrimSpace(lines[start-1]), "#") {
			start--
		}
		found := header{line: i, start: start}
		if profiles, ok := parsed["profiles"].(map[string]any); ok {
			for name, table := range profiles {
				if inner, ok := table.(map[string]any); ok && len(inner) == 0 {
					found.name = name
				}
			}
		}
		headers = append(headers, found)
	}
	tables := map[string]profileTable{}
	for i, found := range headers {
		if found.name == "" {
			continue
		}
		table := profileTable{start: found.start, end: len(lines)}
		if i+1 < len(headers) {
			table.end = headers[i+1].start
		}
		for _, line := range lines[table.start:table.end] {
			if strings.Contains(line, `"""`) || strings.Contains(line, "'''") {
				table.multiline = true
			}
			if comment := tomlComment(line); comment != "" {
				table.comments = append(table.comments, comment)
			}
		}
		tables[found.name] = table
	}
	return tables
}

// tomlComment returns the comment of a line outside multi-line strings.
func tomlComment(line string) string {
	quote := byte(0)
	for i := 0; i < len(line); i++ {
		switch char := line[i]; {
		case quote == '"' && char == '\\':
			i++
		case quote != 0:
			if char == quote {
				quote = 0
			}
		case char == '"' || char == '\'':
			quote = char
		case char == '#':
			return strings.TrimSpace(line[i:])
		}
	}
	return ""
}
