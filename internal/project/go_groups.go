package project

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

const (
	maxGoCases       = 64
	maxGoFilterBytes = 4096
)

type goGroup struct {
	key       string
	selectors []string
}

// GoSelectors lists the exact cases in a shared package invocation.
func (p VerificationPlan) GoSelectors() []string {
	if p.goGroup == nil {
		return nil
	}
	return slices.Clone(p.goGroup.selectors)
}

// Preserve the individual approval as the evidence fingerprint. The batch
// also authorizes the precise selection and command used by this launch.
func (p VerificationPlan) batchDigest() string {
	if p.goGroup == nil {
		return p.Approval
	}
	return fingerprint(struct {
		Check, Group       string
		Command, Selectors []string
	}{p.Approval, p.goGroup.key, p.Command, p.goGroup.selectors})
}

// Only normalize the generated exact filter. Custom commands, subtests,
// additional flags and different package arguments cannot be combined.
func (p VerificationPlan) goFamily() (string, string) {
	if !p.groupGo || p.goGroup != nil || p.ResultFormat != "go-test-json" || len(p.Command) == 0 {
		return "", ""
	}
	pkg, test, ok := strings.Cut(p.Selector, "::")
	if !ok || !goTestIdentifier.MatchString(test) || !slices.Equal(p.Command, goTestCommand(p.Command[0], "^"+test+"$", pkg, p.TimeoutSeconds)) {
		return "", ""
	}
	p.Profile, p.Selector = "", ""
	p.Command = goTestCommand(p.Command[0], "", pkg, p.TimeoutSeconds)
	return p.runKey(), test
}

// GroupGoChecks runs after impact filtering, before preview or approval.
// Retain check order and sort unique names independently of mapping order.
func GroupGoChecks(plans []VerificationPlan) {
	families := make(map[string]map[string][]int)
	for i, p := range plans {
		key, test := p.goFamily()
		if key == "" {
			continue
		}
		if families[key] == nil {
			families[key] = make(map[string][]int)
		}
		families[key][test] = append(families[key][test], i)
	}
	for key, byName := range families {
		var names []string
		size := len("^()$")
		flush := func() {
			if len(names) > 1 {
				selectors := make([]string, len(names))
				escaped := make([]string, len(names))
				for i, name := range names {
					selectors[i] = plans[byName[name][0]].Selector
					escaped[i] = regexp.QuoteMeta(name)
				}
				filter := "^(" + strings.Join(escaped, "|") + ")$"
				group := &goGroup{key: fingerprint([]string{key, filter}), selectors: selectors}
				for _, name := range names {
					for _, index := range byName[name] {
						p := &plans[index]
						p.Command = goTestCommand(p.Command[0], filter, p.Command[len(p.Command)-1], p.TimeoutSeconds)
						p.goGroup = group
					}
				}
			}
			names = nil
			size = len("^()$")
		}
		for _, name := range slices.Sorted(maps.Keys(byName)) {
			n := len(regexp.QuoteMeta(name))
			if len(names) == maxGoCases || size+1+n > maxGoFilterBytes {
				flush()
			}
			if size+n > maxGoFilterBytes {
				continue
			}
			if len(names) > 0 {
				size++
			}
			names = append(names, name)
			size += n
		}
		flush()
	}
}
