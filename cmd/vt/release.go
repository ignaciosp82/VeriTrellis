package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"veritrellis/internal/project"
)

const releaseUsage = "vt release verify --base <revision> [--target <revision>] [--policy <file>] [--report-url <url>] [--format text|json]"

var errReleaseRejected = errors.New("release rejected")
var errReleaseIncomplete = errors.New("release incomplete")

func verifyRelease(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt release verify", flag.ContinueOnError)
	flags.SetOutput(out)
	base := flags.String("base", "", "previous release revision or tag")
	target := flags.String("target", "HEAD", "release candidate revision or tag; must be checked out")
	path := flags.String("policy", "", "optional gate policy with release thresholds and exceptions")
	reportURL := flags.String("report-url", "", "relative or HTTPS report link for evidence anchors")
	format := flags.String("format", "text", "text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || strings.TrimSpace(*base) == "" || strings.TrimSpace(*target) == "" || (*format != "text" && *format != "json") {
		return errors.New("use " + releaseUsage)
	}
	link, err := reportLink(*reportURL)
	if err != nil {
		return err
	}
	var policy *project.GatePolicy
	if *path != "" {
		file, err := os.Open(*path)
		if err != nil {
			return err
		}
		defer file.Close()
		parsed, err := project.ReadGatePolicy(file)
		if err != nil {
			return err
		}
		policy = &parsed
	}
	assessment, err := project.VerifyRelease(ctx, root, *base, *target, policy, link, time.Now())
	if err != nil {
		return err
	}
	if *format == "json" {
		err = json.NewEncoder(out).Encode(assessment)
	} else {
		err = writeReleaseAssessment(out, assessment)
	}
	if err != nil {
		return err
	}
	switch assessment.Decision {
	case project.ReleaseRejected:
		return errReleaseRejected
	case project.ReleaseIncomplete:
		return errReleaseIncomplete
	}
	return nil
}

func writeReleaseAssessment(out io.Writer, a project.ReleaseAssessment) error {
	var b strings.Builder
	short := func(commit string) string { return commit[:min(12, len(commit))] }
	fmt.Fprintf(&b, "Release %s: %s (%s) -> %s (%s)\n", a.Decision, a.Base.Name, short(a.Base.Commit), a.Target.Name, short(a.Target.Commit))
	for _, reason := range a.Reasons {
		fmt.Fprintln(&b, "Reason:", reason)
	}
	fmt.Fprintf(&b, "Scope: %d changed files, %d with unknown impact, %d potentially affected requirements\n",
		a.Scope.ChangedFiles, a.Scope.UnknownImpact, len(a.Scope.AffectedRequirements))
	fmt.Fprintf(&b, "Requirements: %d (VERIFIED %d, FAILED %d, PARTIALLY_VERIFIED %d, NEEDS_REVIEW %d)\n", a.Scope.Requirements,
		a.Requirement["VERIFIED"], a.Requirement["FAILED"], a.Requirement["PARTIALLY_VERIFIED"], a.Requirement["NEEDS_REVIEW"])
	fmt.Fprintf(&b, "Criteria: %d (VERIFIED %d, FAILED %d, PENDING %d)\n", a.Scope.Criteria,
		a.Criterion["VERIFIED"], a.Criterion["FAILED"], a.Criterion["PENDING"])
	section := func(title string, findings []project.ReleaseFinding) {
		fmt.Fprintf(&b, "%s: %d\n", title, len(findings))
		for _, f := range findings {
			fmt.Fprintf(&b, "  %s %s / %s", f.State, f.Requirement, f.Criterion)
			if f.Selector != "" {
				fmt.Fprintf(&b, " %s", f.Selector)
			}
			if f.Profile != "" {
				fmt.Fprintf(&b, " [%s]", f.Profile)
			}
			if f.Reason != "" {
				fmt.Fprintf(&b, ": %s", f.Reason)
			}
			if f.Base != nil {
				fmt.Fprintf(&b, " base evidence %d %s", f.Base.ID, f.Base.Result)
			}
			if f.Head != nil {
				fmt.Fprintf(&b, " target evidence %d %s", f.Head.ID, f.Head.Result)
			}
			fmt.Fprintln(&b)
		}
	}
	fmt.Fprintf(&b, "Verified scope changes: %d\n", len(a.ScopeChanges))
	for _, c := range a.ScopeChanges {
		fmt.Fprintf(&b, "  %s %s / %s %s [%s]", c.State, c.Requirement, c.Criterion, c.Selector, c.Profile)
		if c.Base != nil {
			fmt.Fprintf(&b, " base evidence %d", c.Base.ID)
		}
		fmt.Fprintf(&b, " target evidence %d\n", c.Head.ID)
	}
	section("Regressions", a.Regressions)
	section("Failures", a.Failures)
	section("Missing evidence", a.Missing)
	fmt.Fprintln(&b, "Gate:", a.Gate.Result)
	for _, rule := range a.Gate.Rules {
		observed := "unknown"
		if rule.Observed != nil {
			observed = fmt.Sprint(*rule.Observed)
		}
		fmt.Fprintln(&b, strings.TrimRight(fmt.Sprintf("  %s %s observed=%s threshold=%d %s", rule.Name, rule.Result, observed, rule.Threshold, rule.Reason), " "))
		if e := rule.Exception; e != nil {
			fmt.Fprintf(&b, "    waived=%t owner=%s expires=%s reason=%s\n", rule.Waived, e.Owner, e.Expires.Format(time.RFC3339), e.Reason)
		}
	}
	imported, manual := 0, 0
	for _, e := range a.Evidence {
		if e.ImportedFrom != "" {
			imported++
		}
		if e.Kind == "manual" {
			manual++
		}
	}
	fmt.Fprintf(&b, "Evidence: %d current records at %s (%d manual, %d imported)\n", len(a.Evidence), short(a.Target.Commit), manual, imported)
	for _, e := range a.Evidence {
		if e.Link != "" {
			fmt.Fprintf(&b, "  %s / %s %s %d %s\n", e.Requirement, e.Criterion, e.Kind, e.ID, e.Link)
		}
	}
	_, err := io.WriteString(out, b.String())
	return err
}
