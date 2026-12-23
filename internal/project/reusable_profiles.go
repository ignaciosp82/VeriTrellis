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
	Command        []string `toml:"command"`
	ResultFormat   string   `toml:"result_format"`
	TimeoutSeconds int      `toml:"timeout_seconds"`
	Image          string   `toml:"image"`
	Checks         map[string]struct {
		Selector       string `toml:"selector"`
		TimeoutSeconds *int   `toml:"timeout_seconds"`
	} `toml:"checks"`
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
	}
	return nil
}

func (group reusableProfile) expand(cfg *configuration) error {
	if len(group.Checks) == 0 {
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
		command, err := group.commandFor(check.Selector)
		if err != nil {
			return fmt.Errorf("checks.%s: %w", name, err)
		}
		cfg.Profiles[name] = verificationProfile{Command: command, Selector: check.Selector, TimeoutSeconds: timeout, Image: group.Image, ResultFormat: group.ResultFormat}
		if _, err := validateProfile(*cfg, name); err != nil {
			return fmt.Errorf("checks.%s: %w", name, err)
		}
	}
	return nil
}

// Go takes an exact import path and top-level test. Never interpolate a
// selector into a shell, a free-form command or an unanchored regexp.
var goImport = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.~-]*(/[a-zA-Z0-9_][a-zA-Z0-9_.~-]*)*$`)
var goTestIdentifier = regexp.MustCompile(`^Test([A-Z0-9_][a-zA-Z0-9_]*)?$`)

func (group reusableProfile) commandFor(selector string) ([]string, error) {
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
		return []string{group.Command[0], "test", "-json", "-count=1", "-run", "^" + test + "$", prefix}, nil
	case "pytest", "junit-xml":
		return slices.Clone(group.Command), nil
	default:
		return nil, fmt.Errorf("result_format must be go-test-json, pytest or junit-xml")
	}
}
