package project

import (
	"bytes"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type reusableProfile struct {
	GroupByPackage bool                     `toml:"group_by_package"`
	GroupByFile    bool                     `toml:"group_by_file"`
	GroupByCommand bool                     `toml:"group_by_command"`
	MatchPrefix    string                   `toml:"match_prefix"`
	Command        []string                 `toml:"command"`
	ResultFormat   string                   `toml:"result_format"`
	TimeoutSeconds int                      `toml:"timeout_seconds"`
	Image          string                   `toml:"image"`
	Checks         map[string]reusableCheck `toml:"checks"`
}

type reusableCheck struct {
	Selector       string `toml:"selector"`
	TimeoutSeconds *int   `toml:"timeout_seconds"`
	// comments are written above the check when a migration moves it here.
	comments []string
}

// Only the new tables use strict decoding. Existing project settings may
// include extension fields that older releases have always ignored.
func (cfg *configuration) expandReusableProfiles() error {
	if cfg.Profiles == nil {
		cfg.Profiles = make(map[string]verificationProfile)
	}
	for _, name := range slices.Sorted(maps.Keys(cfg.ReusableProfiles)) {
		data, err := toml.Marshal(cfg.ReusableProfiles[name])
		if err != nil {
			return fmt.Errorf("reusable_profiles.%s: %w", name, err)
		}
		var group reusableProfile
		if err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(&group); err != nil {
			if unknown, ok := err.(*toml.StrictMissingError); ok {
				return fmt.Errorf("reusable_profiles.%s: unsupported setting %s", name, strings.Join(unknown.Errors[0].Key(), "."))
			}
			return fmt.Errorf("reusable_profiles.%s: %w", name, err)
		}
		if err := group.expand(cfg); err != nil {
			return fmt.Errorf("reusable_profiles.%s: %w", name, err)
		}
		if group.MatchPrefix != "" {
			if strings.TrimSpace(name) != name || name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, ":\r\n") {
				return fmt.Errorf("invalid automatic profile name %q", name)
			}
			if cfg.automatic == nil {
				cfg.automatic = make(map[string]reusableProfile)
			}
			cfg.automatic[name] = group
		}
	}
	for _, name := range slices.Sorted(maps.Keys(cfg.automatic)) {
		if _, exists := cfg.Profiles[name]; exists {
			return fmt.Errorf("automatic group %q conflicts with a profile name, rename the group", name)
		}
	}
	return nil
}

func (group reusableProfile) expand(cfg *configuration) error {
	for _, option := range []struct {
		name, format string
		enabled      bool
	}{
		{"group_by_package", "go-test-json", group.GroupByPackage},
		{"group_by_file", "pytest", group.GroupByFile},
		{"group_by_command", "junit-xml", group.GroupByCommand},
	} {
		if option.enabled && group.ResultFormat != option.format {
			return fmt.Errorf("%s requires %s", option.name, option.format)
		}
	}
	if len(group.Checks) == 0 && group.MatchPrefix == "" {
		return fmt.Errorf("checks must contain at least one named selector")
	}
	if group.TimeoutSeconds < 1 || group.TimeoutSeconds > 86400 {
		return fmt.Errorf("timeout_seconds must be between 1 and 86400")
	}
	if len(group.Command) == 0 || strings.TrimSpace(group.Command[0]) == "" {
		return fmt.Errorf("command requires an executable")
	}
	for _, arg := range group.Command {
		if strings.ContainsRune(arg, 0) {
			return fmt.Errorf("command arguments cannot contain NUL")
		}
	}
	if cfg.Security.ExecutionMode == "docker" && !dockerImageID.MatchString(group.Image) {
		return fmt.Errorf("Docker requires a pinned sha256 image ID")
	}
	if cfg.Security.ExecutionMode == "local" && group.Image != "" {
		return fmt.Errorf("image requires Docker execution mode")
	}
	if group.MatchPrefix != "" {
		if err := group.validateScope(); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(group.Checks)) {
		if strings.TrimSpace(name) == "" || strings.HasPrefix(name, "-") {
			return fmt.Errorf("invalid check name %q", name)
		}
		if _, exists := cfg.Profiles[name]; exists {
			return fmt.Errorf("duplicate profile name %q", name)
		}
		check := group.Checks[name]
		timeout := group.TimeoutSeconds
		if check.TimeoutSeconds != nil {
			timeout = *check.TimeoutSeconds
		}
		profile, err := group.bind(*cfg, check.Selector, timeout)
		if err != nil {
			return fmt.Errorf("checks.%s: %w", name, err)
		}
		cfg.Profiles[name] = profile
	}
	return nil
}

func (group reusableProfile) bind(cfg configuration, selector string, timeout int) (verificationProfile, error) {
	command, err := group.commandFor(selector, timeout)
	if err != nil {
		return verificationProfile{}, err
	}
	profile := verificationProfile{Command: command, Selector: selector, TimeoutSeconds: timeout, Image: group.Image, ResultFormat: group.ResultFormat, groupable: group.GroupByPackage || group.GroupByFile || group.GroupByCommand}
	return validateDeclaration(cfg, profile)
}

// Go takes an exact import path and top-level test. Never interpolate a
// selector into a shell, a free-form command or an unanchored regexp.
var goImport = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.~-]*(/[a-zA-Z0-9_][a-zA-Z0-9_.~-]*)*$`)
var goTestIdentifier = regexp.MustCompile(`^Test([A-Z0-9_][a-zA-Z0-9_]*)?$`)

func (group reusableProfile) commandFor(selector string, timeout int) ([]string, error) {
	prefix, test, ok := strings.Cut(selector, "::")
	if !ok || strings.TrimSpace(prefix) == "" || strings.TrimSpace(test) == "" || strings.ContainsAny(selector, "\x00\r\n") {
		return nil, fmt.Errorf("selector must identify one case using ::")
	}
	switch group.ResultFormat {
	case "go-test-json":
		if len(group.Command) != 1 {
			return nil, fmt.Errorf("Go command must contain only the executable")
		}
		if !goImport.MatchString(prefix) || strings.Contains(prefix, "...") || strings.HasSuffix(prefix, ".go") || prefix == "all" || prefix == "std" || prefix == "cmd" || !goTestIdentifier.MatchString(test) {
			return nil, fmt.Errorf("Go selector must use an exact import/path::TestName")
		}
		return goTestCommand(group.Command[0], "^"+test+"$", prefix, timeout), nil
	case "pytest", "junit-xml":
		return slices.Clone(group.Command), nil
	default:
		return nil, fmt.Errorf("result_format must be go-test-json, pytest or junit-xml")
	}
}

// go test stops a test binary after 10 minutes by default. Pass a later limit
// when the profile allows that long, so vt's own timeout decides first and the
// binary still ends if vt can only stop the go command.
func goTestCommand(executable, filter, pkg string, timeout int) []string {
	command := []string{executable, "test", "-json", "-count=1"}
	if timeout >= 600 {
		command = append(command, fmt.Sprintf("-timeout=%ds", timeout+60))
	}
	return append(command, "-run", filter, pkg)
}
