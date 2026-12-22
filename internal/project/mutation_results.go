package project

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path"
	"slices"
	"strings"
	"unicode"
)

// Mutation reports follow the mutation-testing-elements JSON schema that
// Stryker and compatible tools write. The command writes one report into a
// directory that vt creates for each execution, so a stale report cannot be
// credited.
const (
	mutationFormat          = "mutation-json"
	mutationReportVariable  = "VT_REPORT_DIR"
	mutationDockerReportDir = "/tmp/vt-report"
	mutationReportLimit     = 32 << 20
	// mutantDetailLimit bounds the mutants kept with the evidence. The counts
	// always cover the whole report.
	mutantDetailLimit = 100
	mutantTestLimit   = 5
	mutantTextLimit   = 200
)

// Mutant statuses of the report schema that are kept with their location,
// those that point to a gap in the tests first.
var mutantDetailOrder = []string{"Survived", "NoCoverage", "RuntimeError", "Pending", "Timeout"}

// MutationSummary is the normalized mutation report kept with the evidence.
// Error says why a report could not be judged. Its counts are kept when the
// report was readable but the run was incomplete or inconsistent.
type MutationSummary struct {
	Tool         string `json:"tool,omitempty"`
	ToolVersion  string `json:"tool_version,omitempty"`
	MinimumScore int    `json:"minimum_score"`
	Files        int    `json:"files"`
	// Score is killed / (killed + survived) as a percentage, or null when no
	// mutant was killed or survived.
	Score        *float64 `json:"score"`
	Killed       int      `json:"killed"`
	Survived     int      `json:"survived"`
	NoCoverage   int      `json:"no_coverage"`
	Timeout      int      `json:"timeout"`
	RuntimeError int      `json:"runtime_error"`
	CompileError int      `json:"compile_error"`
	Ignored      int      `json:"ignored"`
	Pending      int      `json:"pending"`
	// Mutants lists the mutants that survived, had no coverage or have no
	// verdict, up to a limit. Omitted counts the rest of them.
	Mutants []Mutant `json:"mutants"`
	Omitted int      `json:"omitted,omitempty"`
	Error   string   `json:"error,omitempty"`
}

// Mutant locates one mutation and the tests that covered it.
type Mutant struct {
	ID          string   `json:"id"`
	Status      string   `json:"status"`
	File        string   `json:"file"`
	Line        int      `json:"line"`
	Column      int      `json:"column"`
	Mutator     string   `json:"mutator"`
	Replacement string   `json:"replacement,omitempty"`
	Tests       []string `json:"tests,omitempty"`
	// TestCount is the number of covering tests, which can exceed len(Tests).
	TestCount int `json:"test_count,omitempty"`
}

func validateMinimumScore(score int) error {
	if score < 1 || score > 100 {
		return errors.New("mutation.minimum_score must be between 1 and 100")
	}
	return nil
}

func validateMutationProfile(profile verificationProfile) error {
	if !projectPath(profile.Selector) {
		return errors.New("mutation report selectors must be the mutated file or directory relative to the project root, with forward slashes, for example src/cart.ts")
	}
	return nil
}

// projectPath accepts a clean relative path inside the project.
func projectPath(name string) bool {
	return name != "" && !strings.Contains(name, `\`) && !path.IsAbs(name) && path.Clean(name) == name &&
		name != "." && name != ".." && !strings.HasPrefix(name, "../")
}

func mutationError(minimum int, reason string) *MutationSummary {
	return &MutationSummary{MinimumScore: minimum, Mutants: []Mutant{}, Error: reason}
}

// mutationOutcome judges the reports left by a mutation run. exitCode is nil
// when the command did not exit normally, and the outcome is then kept.
func mutationOutcome(reports []reportFile, readErr error, plan VerificationPlan, outcome string, exitCode *int) (string, *MutationSummary) {
	minimum := plan.MinimumScore
	switch {
	case exitCode == nil && outcome == "TIMEOUT":
		return outcome, mutationError(minimum, "the mutation run did not finish before the profile timeout")
	case exitCode == nil:
		return "ERROR", mutationError(minimum, "the mutation tool did not start or did not exit normally")
	case readErr != nil:
		return "ERROR", mutationError(minimum, readErr.Error())
	case len(reports) != 1:
		return "ERROR", mutationError(minimum, fmt.Sprintf("expected one JSON report in the report directory, found %d (exit code %d)", len(reports), *exitCode))
	}
	root := plan.Root
	if plan.Docker != nil {
		root = "/work"
	}
	summary, err := normalizeMutation(reports[0].data, root, plan.Selector)
	if err != nil {
		return "ERROR", mutationError(minimum, err.Error())
	}
	summary.MinimumScore = minimum
	if reason := summary.incomplete(); reason != "" {
		summary.Error = reason
		return "ERROR", summary
	}
	if !summary.meetsMinimum() {
		return "FAILED", summary
	}
	if *exitCode != 0 {
		summary.Error = fmt.Sprintf("the report meets the minimum score but the command exited %d", *exitCode)
		return "ERROR", summary
	}
	return "PASSED", summary
}

// incomplete says why the counts cannot decide the check. Timeouts, compile
// errors and ignored mutants are normal results of a finished run.
func (s *MutationSummary) incomplete() string {
	switch {
	case s.Pending > 0 || s.RuntimeError > 0:
		return fmt.Sprintf("incomplete run: %d pending and %d with runtime errors", s.Pending, s.RuntimeError)
	case s.Killed+s.Survived == 0:
		return "unknown score: no mutant was killed or survived"
	}
	return ""
}

func (s *MutationSummary) meetsMinimum() bool {
	return s.Killed*100 >= s.MinimumScore*(s.Killed+s.Survived)
}

func mutationScore(killed, survived int) *float64 {
	if killed+survived == 0 {
		return nil
	}
	// Round down, so that a surviving mutant never shows as 100%.
	score := math.Floor(float64(killed)*10000/float64(killed+survived)) / 100
	return &score
}

func (s *MutationSummary) count(status string) *int {
	switch status {
	case "Killed":
		return &s.Killed
	case "Survived":
		return &s.Survived
	case "NoCoverage":
		return &s.NoCoverage
	case "Timeout":
		return &s.Timeout
	case "RuntimeError":
		return &s.RuntimeError
	case "CompileError":
		return &s.CompileError
	case "Ignored":
		return &s.Ignored
	case "Pending":
		return &s.Pending
	}
	return nil
}

func normalizeMutation(data []byte, root, selector string) (*MutationSummary, error) {
	var report struct {
		SchemaVersion string `json:"schemaVersion"`
		ProjectRoot   string `json:"projectRoot"`
		Framework     struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"framework"`
		Files map[string]struct {
			Mutants *[]struct {
				ID          string `json:"id"`
				MutatorName string `json:"mutatorName"`
				Replacement string `json:"replacement"`
				Status      string `json:"status"`
				Location    struct {
					Start struct {
						Line   int `json:"line"`
						Column int `json:"column"`
					} `json:"start"`
				} `json:"location"`
				CoveredBy []string `json:"coveredBy"`
			} `json:"mutants"`
		} `json:"files"`
		TestFiles map[string]struct {
			Tests []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"tests"`
		} `json:"testFiles"`
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, errors.New("the mutation report is not valid JSON of the mutation testing schema")
	}
	if major, _, _ := strings.Cut(report.SchemaVersion, "."); major != "1" && major != "2" {
		return nil, fmt.Errorf("unsupported mutation report schema version %q", report.SchemaVersion)
	}
	if len(report.Files) == 0 {
		return nil, errors.New("the mutation report lists no files")
	}
	tests := make(map[string]string)
	for file, item := range report.TestFiles {
		for _, test := range item.Tests {
			name := test.Name
			// Some runners report a whole test file as one test named after it.
			if file != "" && name != file {
				name = file + "::" + name
			}
			tests[test.ID] = clip(name)
		}
	}
	summary := &MutationSummary{Tool: clip(report.Framework.Name), ToolVersion: clip(report.Framework.Version), Mutants: []Mutant{}}
	for name, file := range report.Files {
		location, ok := mutatedPath(name, report.ProjectRoot, root)
		if !ok {
			return nil, fmt.Errorf("the mutation report covers %s, outside this checkout", clip(name))
		}
		if location != selector && !strings.HasPrefix(location, selector+"/") {
			return nil, fmt.Errorf("the mutation report covers %s, outside the selected %s", clip(location), selector)
		}
		if file.Mutants == nil {
			return nil, fmt.Errorf("the mutation report has no mutants list for %s", clip(location))
		}
		summary.Files++
		seen := make(map[string]bool)
		for _, item := range *file.Mutants {
			total := summary.count(item.Status)
			start := item.Location.Start
			switch {
			case total == nil:
				return nil, fmt.Errorf("unknown mutant status %q", clip(item.Status))
			case clip(item.ID) == "" || seen[item.ID]:
				return nil, fmt.Errorf("%s has a missing or repeated mutant ID", clip(location))
			case clip(item.MutatorName) == "" || start.Line < 1 || start.Column < 1:
				return nil, fmt.Errorf("mutant %s of %s has no mutator or location", clip(item.ID), clip(location))
			}
			seen[item.ID] = true
			*total++
			if !slices.Contains(mutantDetailOrder, item.Status) {
				continue
			}
			mutant := Mutant{ID: clip(item.ID), Status: item.Status, File: location, Line: start.Line, Column: start.Column,
				Mutator: clip(item.MutatorName), Replacement: clip(item.Replacement), TestCount: len(item.CoveredBy)}
			for _, id := range item.CoveredBy[:min(len(item.CoveredBy), mutantTestLimit)] {
				mutant.Tests = append(mutant.Tests, cmp.Or(tests[id], clip(id)))
			}
			summary.Mutants = append(summary.Mutants, mutant)
		}
	}
	slices.SortFunc(summary.Mutants, func(a, b Mutant) int {
		return cmp.Or(slices.Index(mutantDetailOrder, a.Status)-slices.Index(mutantDetailOrder, b.Status),
			strings.Compare(a.File, b.File), a.Line-b.Line, a.Column-b.Column, strings.Compare(a.ID, b.ID))
	})
	if extra := len(summary.Mutants) - mutantDetailLimit; extra > 0 {
		summary.Mutants, summary.Omitted = slices.Clone(summary.Mutants[:mutantDetailLimit]), extra
	}
	summary.Score = mutationScore(summary.Killed, summary.Survived)
	return summary, nil
}

// clip shortens text taken from a report, keeps it on one line and drops
// control characters, which could change what a terminal shows.
func clip(text string) string {
	text = strings.Join(strings.Fields(printable(strings.ToValidUTF8(text, ""))), " ")
	if len(text) > mutantTextLimit {
		text = strings.ToValidUTF8(text[:mutantTextLimit], "") + "…"
	}
	return text
}

// printable turns white space into spaces and drops other control characters.
func printable(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, text)
}

// mutatedPath resolves a reported file against the root of the checkout. The
// report names files relative to its own projectRoot when it has one.
func mutatedPath(name, projectRoot, root string) (string, bool) {
	slash := func(value string) string { return strings.TrimSuffix(strings.ReplaceAll(value, `\`, "/"), "/") }
	name, projectRoot, root = slash(name), slash(projectRoot), slash(root)
	absolute := func(value string) bool {
		return strings.HasPrefix(value, "/") || len(value) > 1 && value[1] == ':'
	}
	if projectRoot != "" && !absolute(name) {
		name = projectRoot + "/" + name
	}
	if absolute(name) {
		windows := len(root) > 1 && root[1] == ':'
		prefix := root + "/"
		if len(name) <= len(prefix) || name[:len(prefix)] != prefix && !(windows && strings.EqualFold(name[:len(prefix)], prefix)) {
			return "", false
		}
		name = name[len(prefix):]
	}
	name = path.Clean(name)
	return name, projectPath(name)
}

func encodeMutation(summary *MutationSummary) string {
	if summary == nil {
		return ""
	}
	data, err := json.Marshal(summary)
	if err != nil {
		panic(err) // MutationSummary only holds JSON-compatible values.
	}
	return string(data)
}

func decodeMutation(stored string) (*MutationSummary, error) {
	if stored == "" {
		return nil, nil
	}
	var summary MutationSummary
	if err := json.Unmarshal([]byte(stored), &summary); err != nil {
		return nil, err
	}
	return &summary, nil
}

// validMutation checks a summary received in an evidence bundle against the
// selector and the result it explains.
func validMutation(s *MutationSummary, selector, result string) bool {
	if s == nil {
		return true
	}
	if validateMinimumScore(s.MinimumScore) != nil || s.Mutants == nil || len(s.Mutants) > mutantDetailLimit || s.Omitted < 0 || s.Files < 0 {
		return false
	}
	listed := make(map[string]int)
	for _, mutant := range s.Mutants {
		if !slices.Contains(mutantDetailOrder, mutant.Status) || mutant.ID == "" || mutant.Mutator == "" || mutant.Line < 1 || mutant.Column < 1 ||
			mutant.File != selector && !strings.HasPrefix(mutant.File, selector+"/") ||
			len(mutant.Tests) != min(mutant.TestCount, mutantTestLimit) {
			return false
		}
		listed[mutant.Status]++
	}
	detailed := 0
	for _, status := range []string{"Killed", "Survived", "NoCoverage", "Timeout", "RuntimeError", "CompileError", "Ignored", "Pending"} {
		total := *s.count(status)
		if total < 0 || listed[status] > total {
			return false
		}
		if slices.Contains(mutantDetailOrder, status) {
			detailed += total
		}
	}
	want := mutationScore(s.Killed, s.Survived)
	if detailed != len(s.Mutants)+s.Omitted || (want == nil) != (s.Score == nil) || want != nil && *want != *s.Score {
		return false
	}
	switch result {
	case "PASSED":
		return s.Error == "" && s.Files > 0 && s.incomplete() == "" && s.meetsMinimum()
	case "FAILED":
		return s.Error == "" && s.Files > 0 && s.incomplete() == "" && !s.meetsMinimum()
	case "ERROR", "TIMEOUT":
		return s.Error != ""
	}
	return false
}

// MutationLines describes a mutation report for text output: a summary line,
// then one line per listed mutant.
func MutationLines(s *MutationSummary) []string {
	if s == nil {
		return nil
	}
	var lines []string
	if s.Files > 0 {
		score := "unknown"
		if s.Score != nil {
			score = fmt.Sprintf("%.2f%%", *s.Score)
		}
		line := fmt.Sprintf("Mutation score: %s (minimum %d%%), %d killed, %d survived, %d without coverage",
			score, s.MinimumScore, s.Killed, s.Survived, s.NoCoverage)
		for _, other := range []struct {
			total int
			label string
		}{{s.Timeout, "timed out"}, {s.RuntimeError, "with runtime errors"}, {s.CompileError, "with compile errors"}, {s.Ignored, "ignored"}, {s.Pending, "pending"}} {
			if other.total > 0 {
				line += fmt.Sprintf(", %d %s", other.total, other.label)
			}
		}
		if s.Tool != "" {
			line += " · " + strings.TrimSpace(s.Tool+" "+s.ToolVersion)
		}
		lines = append(lines, line)
	}
	if s.Error != "" {
		lines = append(lines, "Mutation error: "+s.Error)
	}
	for _, m := range s.Mutants {
		line := fmt.Sprintf("%s %s:%d:%d %s", m.Status, m.File, m.Line, m.Column, m.Mutator)
		if m.Replacement != "" {
			line += " -> " + m.Replacement
		}
		if m.TestCount > 0 {
			line += ", covered by " + strings.Join(m.Tests, ", ")
			if extra := m.TestCount - len(m.Tests); extra > 0 {
				line += fmt.Sprintf(" and %d more", extra)
			}
		}
		lines = append(lines, line)
	}
	if s.Omitted > 0 {
		lines = append(lines, fmt.Sprintf("%d more mutants not listed", s.Omitted))
	}
	// File names and imported summaries can hold control characters.
	for i, line := range lines {
		lines[i] = printable(line)
	}
	return lines
}
