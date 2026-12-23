package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"veritrellis/internal/project"
)

func showDiff(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt diff", flag.ContinueOnError)
	flags.SetOutput(out)
	base := flags.String("base", "", "base revision")
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || (*format != "text" && *format != "json") {
		return errors.New("use vt diff [--base <revision>] [--format text|json]")
	}
	report, err := project.CompareRevisions(ctx, root, *base)
	if err != nil {
		return err
	}
	if *format == "json" {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(report)
	}
	return printDiff(out, report)
}

func printDiff(out io.Writer, report project.RevisionDiff) error {
	var text strings.Builder
	fmt.Fprintf(&text, "Base: %s\nHead: %s\n", report.Base, report.Head)
	if report.ImpactIssue != "" {
		fmt.Fprintf(&text, "Dependency graph not used: %s\n", report.ImpactIssue)
	}
	for _, warning := range report.ImpactWarnings {
		fmt.Fprintf(&text, "Dependency graph warning: %s\n", warning)
	}
	for _, removal := range report.Removed {
		fmt.Fprintln(&text, removal)
	}
	for _, file := range report.Files {
		fmt.Fprintf(&text, "Changed file: %s %s\n", file.Change, file.Path)
	}
	for _, path := range report.Unknown {
		if reason := report.UnknownReasons[path]; reason != "" {
			fmt.Fprintf(&text, "Unknown impact: %s (%s)\n", path, strings.ReplaceAll(reason, "_", " "))
		} else {
			fmt.Fprintln(&text, "Unknown impact:", path)
		}
	}
	for _, id := range report.Affected {
		fmt.Fprintln(&text, "Potentially affected:", id)
	}
	for _, inferred := range report.Inferred {
		fmt.Fprintf(&text, "Inferred: %s / %s via %s\n", inferred.Requirement, inferred.Criterion, impactChain(inferred.Path))
	}
	for _, check := range report.Checks {
		fmt.Fprintf(&text, "%s %s / %s %s", check.State, check.Requirement, check.Criterion, check.Selector)
		if check.Profile != "" {
			fmt.Fprintf(&text, " [%s]", check.Profile)
		}
		if check.BaseEvidence != 0 || check.HeadEvidence != 0 {
			fmt.Fprintf(&text, " (base evidence %d, head evidence %d)", check.BaseEvidence, check.HeadEvidence)
		}
		if check.Impact == "inferred" {
			fmt.Fprint(&text, " inferred")
		}
		if check.Reason != "" {
			fmt.Fprintf(&text, ": %s", check.Reason)
		}
		fmt.Fprintln(&text)
	}
	_, err := io.WriteString(out, text.String())
	return err
}

func verifyChanged(ctx context.Context, root, base, approval string, dryRun, explicitOnly, isolated bool, format string, out io.Writer) error {
	compare := project.CompareRevisions
	if explicitOnly {
		// Explicit selection does not depend on the graph, so a broken graph must not block it.
		compare = project.CompareExplicitRevisions
	}
	report, err := compare(ctx, root, base)
	if err != nil {
		return err
	}
	if !isolated {
		project.GroupGoChecks(report.Plans)
	}
	const blocked = "BLOCKED: an affected verification profile cannot be prepared"
	for _, check := range report.Checks {
		if (check.Affected || check.Impact == "inferred" && !explicitOnly) && check.State == "BLOCKED" {
			if format == "json" {
				if err := writeVerificationPreview(out, report.Plans, &report, "", blocked); err != nil {
					return err
				}
			} else if err := printDiff(out, report); err != nil {
				return err
			}
			return errors.New(blocked)
		}
	}
	if format == "json" {
		var digest string
		if len(report.Plans) != 0 {
			digest = report.Approval()
		}
		return writeVerificationPreview(out, report.Plans, &report, digest, "")
	}
	if err := printDiff(out, report); err != nil {
		return err
	}
	if len(report.Plans) == 0 {
		message := "No runnable checks selected from explicit links."
		if report.ImpactGraph != "" && !explicitOnly {
			message = "No runnable checks selected from explicit links or the dependency graph."
		}
		_, err := fmt.Fprintln(out, message)
		return err
	}
	if dryRun {
		for i, plan := range report.Plans {
			if err := printGoGroup(out, plan); err != nil {
				return err
			}
			origin := ""
			if path := report.PlanImpact(i); path != nil {
				origin = " (inferred via " + impactChain(path) + ")"
			}
			if _, err := fmt.Fprintf(out, "Selected: %s / %s [%s]%s\nCommand: %q\nTest: %s\nTimeout: %d seconds\n",
				plan.Requirement, plan.Criterion, plan.Profile, origin, plan.DisplayCommand(), displaySelector(plan.Selector), plan.TimeoutSeconds); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(out, selectionSummary(report)); err != nil {
			return err
		}
		_, err := fmt.Fprintln(out, "Approval:", report.Approval())
		return err
	}
	if approval == "" || approval != report.Approval() {
		return errors.New("BLOCKED: approval does not match the changed-check batch; run with --dry-run first")
	}
	var incomplete bool
	shared := project.NewSharedRuns(report.Plans)
	for _, plan := range report.Plans {
		result, err := shared.Execute(ctx, plan, plan.Approval)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "Result: %s %s / %s [%s], evidence %d\n",
			project.ResultLabel(result.Outcome, result.FailureKind), plan.Requirement, plan.Criterion, plan.Profile, result.ID); err != nil {
			return err
		}
		if err := writeFindings(out, result, "  "); err != nil {
			return err
		}
		incomplete = incomplete || result.Outcome != "PASSED"
	}
	if _, err := fmt.Fprintln(out, sharedRunSummary(shared, len(report.Plans))); err != nil {
		return err
	}
	updated, err := compare(ctx, root, report.Base)
	if err != nil {
		return err
	}
	if err := printDiff(out, updated); err != nil {
		return err
	}
	if incomplete {
		return errors.New("one or more changed checks did not pass")
	}
	return nil
}

// impactChain renders a dependency explanation from the changed file, through the modules that
// depend on its module, to the linked file.
func impactChain(path []string) string {
	if len(path) < 3 {
		return strings.Join(path, " -> ")
	}
	modules, last := path[1:len(path)-1], path[len(path)-1]
	if len(modules) == 1 {
		return fmt.Sprintf("%s (%s), same module as %s", path[0], modules[0], last)
	}
	return fmt.Sprintf("%s (%s) used by %s (%s)", path[0], modules[0], strings.Join(modules[1:], ", used by "), last)
}

func selectionSummary(report project.RevisionDiff) string {
	explicit, inferred := report.SelectedCounts()
	summary := fmt.Sprintf("Selected %d of %d runnable checks: %d explicit, %d inferred", explicit+inferred, report.Runnable, explicit, inferred)
	if len(report.Unknown) == 1 {
		return summary + "; 1 file with unknown impact."
	}
	return fmt.Sprintf("%s; %d files with unknown impact.", summary, len(report.Unknown))
}
