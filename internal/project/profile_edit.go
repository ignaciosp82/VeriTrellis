package project

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// appendProfileGroups adds reusable groups at the end of a configuration and
// keeps every other byte. It fails rather than guess when the result would
// change anything else.
func appendProfileGroups(data []byte, groups map[string]reusableProfile) ([]byte, error) {
	lines := splitLines(data)
	ending := "\n"
	if len(lines) > 0 && lineEnding(lines[0]) != "" {
		ending = lineEnding(lines[0])
	}
	var text strings.Builder
	text.Write(data)
	if len(lines) > 0 && lineEnding(lines[len(lines)-1]) == "" {
		text.WriteString(ending)
	}
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		if text.Len() > 0 {
			text.WriteString(ending)
		}
		for _, line := range groups[name].render(name) {
			text.WriteString(line + ending)
		}
	}
	after := []byte(text.String())

	var before, got map[string]any
	if err := toml.Unmarshal(data, &before); err != nil {
		return nil, err
	}
	if err := toml.Unmarshal(after, &got); err != nil {
		return nil, fmt.Errorf("vt cannot extend the layout of this configuration: %w", err)
	}
	added, _ := got["reusable_profiles"].(map[string]any)
	for name := range groups {
		if _, ok := added[name]; !ok {
			return nil, errors.New("vt cannot extend the layout of this configuration")
		}
		delete(added, name)
	}
	if _, existed := before["reusable_profiles"]; len(added) == 0 && !existed {
		delete(got, "reusable_profiles")
	}
	if !reflect.DeepEqual(got, before) && len(got)+len(before) > 0 {
		return nil, errors.New("vt cannot extend this configuration without changing other settings")
	}
	return after, nil
}

// render writes a group as TOML tables.
func (group reusableProfile) render(name string) []string {
	command := make([]string, len(group.Command))
	for i, arg := range group.Command {
		command[i] = tomlString(arg)
	}
	table := "reusable_profiles." + tomlKey(name)
	lines := []string{"[" + table + "]"}
	if group.MatchPrefix != "" {
		lines = append(lines, "match_prefix = "+tomlString(group.MatchPrefix))
	}
	lines = append(lines, "command = ["+strings.Join(command, ", ")+"]", "result_format = "+tomlString(group.ResultFormat),
		fmt.Sprintf("timeout_seconds = %d", group.TimeoutSeconds))
	if group.Image != "" {
		lines = append(lines, "image = "+tomlString(group.Image))
	}
	if len(group.Checks) > 0 {
		lines = append(lines, "", "["+table+".checks]")
	}
	for _, name := range slices.Sorted(maps.Keys(group.Checks)) {
		check := group.Checks[name]
		entry := tomlKey(name) + " = { selector = " + tomlString(check.Selector)
		if check.TimeoutSeconds != nil {
			entry += fmt.Sprintf(", timeout_seconds = %d", *check.TimeoutSeconds)
		}
		lines = append(append(lines, check.comments...), entry+" }")
	}
	return lines
}

// tomlString writes a basic string. TOML and Go differ on the escapes of
// control characters, so those use the \uXXXX form that both accept.
func tomlString(value string) string {
	var out strings.Builder
	out.WriteByte('"')
	for _, r := range value {
		switch {
		case r == '"' || r == '\\':
			out.WriteString(`\` + string(r))
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&out, `\u%04X`, r)
		default:
			out.WriteRune(r)
		}
	}
	out.WriteByte('"')
	return out.String()
}

func tomlKey(name string) string {
	bare := name != "" && strings.IndexFunc(name, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	}) < 0
	if bare {
		return name
	}
	return tomlString(name)
}

// uniqueName returns the name, or the name with the first free number.
func uniqueName(name string, taken map[string]bool) string {
	result := name
	for i := 2; taken[result]; i++ {
		result = name + "-" + strconv.Itoa(i)
	}
	taken[result] = true
	return result
}
