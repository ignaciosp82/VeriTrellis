package project

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func (g reusableProfile) validateScope() error {
	p := g.MatchPrefix
	if strings.TrimSpace(p) != p || strings.ContainsAny(p, "\x00\r\n*?[]") || strings.HasPrefix(p, "-") || strings.HasPrefix(p, "@") ||
		!(strings.HasSuffix(p, "::") || strings.HasSuffix(p, "/") || strings.HasSuffix(p, ".")) {
		return fmt.Errorf("match_prefix must be a literal prefix ending in ::, / or .")
	}
	switch g.ResultFormat {
	case "go-test-json", "pytest":
		if len(g.Command) != 1 {
			return fmt.Errorf("%s requires a single executable", g.ResultFormat)
		}
	case "junit-xml":
	default:
		return fmt.Errorf("match_prefix requires go-test-json, pytest or junit-xml")
	}
	return nil
}

// Index exact bindings first. Both explicit and inferred checks then use
// the same profile lookup, approval, revalidation and evidence machinery.
func (cfg configuration) profilesBySelector() map[string][]string {
	bySelector := make(map[string][]string)
	for _, name := range slices.Sorted(maps.Keys(cfg.Profiles)) {
		selector := cfg.Profiles[name].Selector
		bySelector[selector] = append(bySelector[selector], name)
	}
	return bySelector
}

func (cfg *configuration) resolveMappedProfiles(root string) error {
	docs, err := loadMappings(root, cfg.Paths.Mappings)
	if err != nil {
		return err
	}
	explicit := cfg.profilesBySelector()
	selectors := map[string]bool{}
	for _, doc := range docs.documents {
		for _, item := range doc.Requirements {
			for _, criterion := range item.Criteria {
				for _, selector := range criterion.Tests {
					if len(explicit[selector]) == 0 {
						selectors[selector] = true
					}
				}
			}
		}
	}
	cfg.selectionIssues = make(map[string]string)
	for _, selector := range slices.Sorted(maps.Keys(selectors)) {
		candidates, profiles, rejected := cfg.matchScopes(selector)
		for i, name := range candidates {
			key := name + ":" + selector
			if _, exists := cfg.Profiles[key]; exists {
				return fmt.Errorf("generated profile %q collides with an explicit name, rename the explicit check", key)
			}
			cfg.Profiles[key] = profiles[i]
		}
		if issue := cfg.selectionIssue(selector, candidates, rejected); issue != "" {
			cfg.selectionIssues[selector] = issue
		}
	}
	return nil
}

// selectionIssue explains why a selector without an explicit profile needs a
// decision before a batch can run it.
func (cfg configuration) selectionIssue(selector string, candidates, rejected []string) string {
	switch {
	case len(candidates) > 1:
		return fmt.Sprintf("ambiguous selector %q matches %s. Choose --profile for a single check or add a named check for batches", selector, strings.Join(candidates, ", "))
	case len(candidates) == 0 && len(rejected) > 0:
		// Without an execution mode no selector can run, so do not blame this one.
		if err := cfg.validateExecution(); err != nil {
			return fmt.Sprintf("cannot run %q: %s", selector, strings.TrimPrefix(err.Error(), "BLOCKED: "))
		}
		return fmt.Sprintf("invalid selector %q for %s. Correct the mapping or runner settings", selector, strings.Join(rejected, ", "))
	}
	return ""
}

// matchScopes binds a selector to every reusable group whose scope covers it,
// in name order, and explains the groups that cannot run it.
func (cfg configuration) matchScopes(selector string) (names []string, profiles []verificationProfile, rejected []string) {
	for _, name := range slices.Sorted(maps.Keys(cfg.automatic)) {
		group := cfg.automatic[name]
		if !strings.HasPrefix(selector, group.MatchPrefix) {
			continue
		}
		if strings.IndexFunc(selector, func(r rune) bool { return !strconv.IsPrint(r) }) >= 0 {
			rejected = append(rejected, name+" (non-printable characters)")
			continue
		}
		profile, err := group.bind(cfg, selector, group.TimeoutSeconds)
		if err != nil {
			rejected = append(rejected, fmt.Sprintf("%s (%v)", name, err))
			continue
		}
		names, profiles = append(names, name), append(profiles, profile)
	}
	return names, profiles, rejected
}

// scopedProfiles names the profiles that a selector without an explicit one
// gets from the reusable scopes once a criterion maps it.
func (cfg configuration) scopedProfiles(selector string) []string {
	names, _, _ := cfg.matchScopes(selector)
	for i := range names {
		names[i] += ":" + selector
	}
	return names
}

func (cfg configuration) unsupported(selector string) string {
	if len(cfg.automatic) == 0 {
		return "no configured profile"
	}
	return fmt.Sprintf("unsupported selector %q. Check match_prefix for %s or define an explicit profile", selector, strings.Join(slices.Sorted(maps.Keys(cfg.automatic)), ", "))
}

func (cfg configuration) selectProfile(criterion CriterionDetails, requested string) (string, error) {
	index := cfg.profilesBySelector()
	choices := map[string]bool{}
	for _, link := range criterion.Tests {
		selector := link.Selector
		names := index[selector]
		if reason := cfg.selectionIssues[selector]; reason != "" && requested == "" {
			return "", fmt.Errorf("BLOCKED: %s", reason)
		}
		if len(names) == 0 && requested == "" {
			return "", fmt.Errorf("%s", cfg.unsupported(selector))
		}
		if len(names) == 0 && strings.HasPrefix(selector, cfg.automatic[requested].MatchPrefix) {
			return "", fmt.Errorf("BLOCKED: %s", cfg.selectionIssues[selector])
		}
		for _, name := range names {
			if requested == "" || name == requested+":"+selector {
				choices[name] = true
			}
		}
	}
	names := slices.Sorted(maps.Keys(choices))
	if len(names) != 1 {
		return "", fmt.Errorf("criterion %q requires one mapped check, use --profile with a concrete name (candidates: %q)", criterion.ID, names)
	}
	return names[0], nil
}
