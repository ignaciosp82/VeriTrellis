package project

import (
	"maps"
	"slices"
)

// A checkGroup is one process shared by distinct checks of a batch. Every
// check keeps its own approval, outcome and evidence.
type checkGroup struct {
	key       string
	selectors []string
}

// caseResult is the outcome of one selected case of a shared process.
type caseResult struct {
	missing     bool // A complete report omitted this selector. Keep ERROR in the legacy projection.
	Outcome     string
	FailureKind string
}

// GroupSelectors lists the exact cases that share the process of this check.
func (p VerificationPlan) GroupSelectors() []string {
	if p.group == nil {
		return nil
	}
	return slices.Clone(p.group.selectors)
}

// Preserve the individual approval as the evidence fingerprint. The batch
// also authorizes the precise selection and command used by this launch.
func (p VerificationPlan) batchDigest() string {
	if p.group == nil {
		return p.Approval
	}
	return fingerprint(struct {
		Check, Group       string
		Command, Selectors []string
	}{p.Approval, p.group.key, p.Command, p.group.selectors})
}

// groupRule bounds the groups of a runner and builds their command. A rule
// without maxBytes has a command that does not grow with its cases.
type groupRule struct {
	maxCases, maxBytes, baseBytes int
	size                          func(name string) int
	command                       func(plan VerificationPlan, names []string) []string
}

var groupRules = map[string]groupRule{
	"go-test-json": goGroupRule,
	"pytest":       pytestGroupRule,
	"junit-xml":    junitGroupRule,
}

// family returns the key shared by the plans that can run in one process with
// this one, and the name of its case there. Custom profiles have none.
func (p VerificationPlan) family() (string, string) {
	if !p.groupable || p.group != nil || len(p.Command) == 0 {
		return "", ""
	}
	name, command := "", []string(nil)
	switch p.ResultFormat {
	case "go-test-json":
		name, command = goFamily(p)
	case "pytest":
		name, command = pytestFamily(p)
	case "junit-xml":
		name, command = p.Selector, p.Command
	}
	if name == "" {
		return "", ""
	}
	p.Profile, p.Selector, p.Command = "", "", command
	return p.runKey(), name
}

// GroupChecks combines the checks of opted-in reusable profiles that one
// process can run and tell apart. It runs after impact filtering, before
// preview or approval. Retain check order and sort unique names independently
// of mapping order.
func GroupChecks(plans []VerificationPlan) {
	families := make(map[string]map[string][]int)
	for i, p := range plans {
		key, name := p.family()
		if key == "" {
			continue
		}
		if families[key] == nil {
			families[key] = make(map[string][]int)
		}
		families[key][name] = append(families[key][name], i)
	}
	for key, byName := range families {
		names := slices.Sorted(maps.Keys(byName))
		rule := groupRules[plans[byName[names[0]][0]].ResultFormat]
		for _, chunk := range rule.split(names) {
			if len(chunk) < 2 {
				continue
			}
			selectors := make([]string, len(chunk))
			for i, name := range chunk {
				selectors[i] = plans[byName[name][0]].Selector
			}
			command := rule.command(plans[byName[chunk[0]][0]], chunk)
			group := &checkGroup{key: fingerprint(append([]string{key}, selectors...)), selectors: selectors}
			for _, name := range chunk {
				for _, index := range byName[name] {
					plans[index].Command = slices.Clone(command)
					plans[index].group = group
				}
			}
		}
	}
}

// split divides sorted names within the limits of the rule. A name that does
// not fit in any command stays out and runs alone.
func (rule groupRule) split(names []string) [][]string {
	var chunks [][]string
	var chunk []string
	size := rule.baseBytes
	for _, name := range names {
		n := 0
		if rule.maxBytes > 0 {
			n = rule.size(name)
			if rule.baseBytes+n > rule.maxBytes {
				continue
			}
		}
		// Each further name adds a separator.
		if len(chunk) == rule.maxCases || len(chunk) > 0 && rule.maxBytes > 0 && size+1+n > rule.maxBytes {
			chunks, chunk, size = append(chunks, chunk), nil, rule.baseBytes
		}
		if len(chunk) > 0 {
			size++
		}
		chunk, size = append(chunk, name), size+n
	}
	return append(chunks, chunk)
}

// forCheck returns the result of one check of a process. A shared process that
// did not decide a case leaves it as an error, never as a pass.
func (result VerificationResult) forCheck(plan VerificationPlan) VerificationResult {
	if plan.group != nil && result.Outcome != "TIMEOUT" {
		decided, ok := result.cases[plan.Selector]
		if !ok {
			decided = caseResult{Outcome: "ERROR"}
		}
		result.Outcome, result.FailureKind = decided.Outcome, decided.FailureKind
	}
	result.cases = nil
	return result
}
