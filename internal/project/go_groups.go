package project

import (
	"regexp"
	"slices"
	"strings"
)

const (
	maxGoCases       = 64
	maxGoFilterBytes = 4096
)

var goGroupRule = groupRule{
	maxCases: maxGoCases, maxBytes: maxGoFilterBytes, baseBytes: len("^()$"),
	size: func(name string) int { return len(regexp.QuoteMeta(name)) },
	command: func(p VerificationPlan, names []string) []string {
		escaped := make([]string, len(names))
		for i, name := range names {
			escaped[i] = regexp.QuoteMeta(name)
		}
		return goTestCommand(p.Command[0], "^("+strings.Join(escaped, "|")+")$", p.Command[len(p.Command)-1], p.TimeoutSeconds)
	},
}

// Only normalize the generated exact filter. Custom commands, subtests,
// additional flags and different package arguments cannot be combined.
func goFamily(p VerificationPlan) (string, []string) {
	pkg, test, ok := strings.Cut(p.Selector, "::")
	if !ok || !goTestIdentifier.MatchString(test) || !slices.Equal(p.Command, goTestCommand(p.Command[0], "^"+test+"$", pkg, p.TimeoutSeconds)) {
		return "", nil
	}
	return test, goTestCommand(p.Command[0], "", pkg, p.TimeoutSeconds)
}
