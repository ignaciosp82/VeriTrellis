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

func showHistory(ctx context.Context, root string, args []string, out io.Writer) error {
	if len(args) > 0 && args[0] == "doctor" {
		return showHistorySecurity(ctx, root, args[1:], out)
	}
	if len(args) > 0 && (args[0] == "stats" || args[0] == "status") {
		return showHistoryDiagnostics(ctx, root, args[0], args[1:], out)
	}
	flags := flag.NewFlagSet("vt history", flag.ContinueOnError)
	flags.SetOutput(out)
	format := flags.String("format", "text", "output format: text or json")
	trend := flags.Bool("trend", false, "summarize verification across recent first-parent revisions")
	limit := flags.Int("limit", project.DefaultTrendLimit, "number of revisions in the trend")
	flaky := flags.Bool("flaky", false, "flag checks that both passed and failed on the same revision and execution context")
	all := flags.Bool("all", false, "with --flaky, also list consistent checks")
	if err := flags.Parse(args); err != nil {
		return err
	}
	limitSet := false
	flags.Visit(func(f *flag.Flag) { limitSet = limitSet || f.Name == "limit" })
	if *all && !*flaky {
		return errors.New("--all requires --flaky")
	}
	if *flaky {
		if *trend || limitSet || flags.NArg() != 0 || (*format != "text" && *format != "json") {
			return errors.New("use vt history --flaky [--all] [--format text|json]")
		}
		return showFlaky(ctx, root, *all, *format, out)
	}
	if *trend {
		if flags.NArg() != 0 || (*format != "text" && *format != "json") {
			return errors.New("use vt history --trend [--limit n] [--format text|json]")
		}
		return showTrend(ctx, root, *limit, *format, out)
	}
	if limitSet {
		return errors.New("--limit requires --trend")
	}
	if flags.NArg() != 1 || strings.TrimSpace(flags.Arg(0)) == "" || (*format != "text" && *format != "json") {
		return errors.New("use vt history [--format text|json] <requirement-id>, vt history --trend [--limit n], vt history --flaky [--all], vt history stats|status [--format text|json] or vt history doctor --security [--format text|json]")
	}
	history, err := project.ReadVerificationHistory(ctx, root, flags.Arg(0))
	if err != nil {
		return err
	}
	if *format == "json" {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(history)
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Verification history for %s %s\n", history.Requirement, history.Title)
	if len(history.Entries) == 0 {
		fmt.Fprintln(&text, "No verification evidence recorded.")
	}
	for _, entry := range history.Entries {
		fmt.Fprintf(&text, "%s  %s  %s #%d  %s", entry.Recorded, entry.Criterion, entry.Kind, entry.ID, entry.Revision)
		if entry.Kind == "manual" {
			fmt.Fprintf(&text, "  reviewer=%q", entry.Author)
		} else {
			fmt.Fprintf(&text, "  profile=%q  selector=%q", entry.Profile, entry.Selector)
		}
		fmt.Fprintf(&text, "  %s", project.ResultLabel(entry.Result, entry.FailureKind))
		if entry.PreviousResult != "" {
			fmt.Fprintf(&text, " (previous: %s)", entry.PreviousResult)
		}
		if entry.ImportedFrom != "" {
			fmt.Fprintf(&text, "  imported from %s", entry.ImportedFrom)
		}
		fmt.Fprintln(&text)
	}
	_, err = io.WriteString(out, text.String())
	return err
}

func showTrend(ctx context.Context, root string, limit int, format string, out io.Writer) error {
	trend, err := project.ReadVerificationTrend(ctx, root, limit)
	if err != nil {
		return err
	}
	if format == "json" {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(trend)
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Verification trend along %d first-parent revisions of %s (oldest first)\n", len(trend.Revisions), shortRevision(trend.Head))
	fmt.Fprintf(&text, "%-9s %-9s %-7s %-8s %-12s %s\n", "REVISION", "VERIFIED", "FAILED", "PARTIAL", "NO EVIDENCE", "CHANGES")
	for _, revision := range trend.Revisions {
		verified := fmt.Sprintf("%d/%d", revision.Counts["VERIFIED"], revision.Total)
		var changes []string
		if revision.Gap {
			changes = append(changes, "GAP")
		}
		for _, id := range revision.Regressions {
			changes = append(changes, "regression "+id)
		}
		for _, id := range revision.Recoveries {
			changes = append(changes, "recovery "+id)
		}
		for _, change := range revision.Added {
			changes = append(changes, "+"+scopeName(change))
		}
		for _, change := range revision.Removed {
			changes = append(changes, "-"+scopeName(change))
		}
		if revision.Scope == project.ScopeCurrent {
			changes = append(changes, "scope: current import")
		}
		line := fmt.Sprintf("%-9s %-9s %-7d %-8d %-12d %s", shortRevision(revision.Revision), verified,
			revision.Counts["FAILED"], revision.Counts["PARTIALLY_VERIFIED"], revision.Counts["NO_EVIDENCE"], strings.Join(changes, ", "))
		fmt.Fprintln(&text, strings.TrimRight(line, " "))
	}
	fmt.Fprintln(&text, "Inspect the attempts behind a requirement with vt history <id>.")
	_, err = io.WriteString(out, text.String())
	return err
}

func showFlaky(ctx context.Context, root string, all bool, format string, out io.Writer) error {
	quality, err := project.ReadTestQuality(ctx, root, all)
	if err != nil {
		return err
	}
	if format == "json" {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(quality)
	}
	var text strings.Builder
	total := 0
	for _, count := range quality.Counts {
		total += count
	}
	fmt.Fprintf(&text, "Test quality across %s by revision and execution context (mixed results are flaky from %d passing or failing attempts)\n",
		plural(total, "check"), quality.MinimumAttempts)
	var errored []project.QualityCheck
	for _, check := range quality.Checks {
		if check.Timeouts+check.Errors != 0 {
			errored = append(errored, check)
		}
		// Checks without an outcome appear with the execution errors unless they were only skipped.
		if check.Status == project.QualityNoOutcome && check.Timeouts+check.Errors != 0 || check.Status == project.QualityConsistent && !all {
			continue
		}
		fmt.Fprintf(&text, "%-12s %s  %d passed, %d failed", check.Status, qualityCheckName(check), check.Passed, check.Failed)
		if check.Skipped != 0 {
			fmt.Fprintf(&text, ", %d skipped", check.Skipped)
		}
		if check.Status == project.QualityUnconfirmed {
			fmt.Fprintf(&text, "; %d more to confirm", quality.MinimumAttempts-check.Decisive())
		}
		fmt.Fprintf(&text, "  evidence %s\n", qualityEvidence(check))
	}
	if len(errored) != 0 {
		fmt.Fprintln(&text, "Execution errors, not counted as passes or failures:")
		for _, check := range errored {
			var counts []string
			if check.Timeouts != 0 {
				counts = append(counts, plural(check.Timeouts, "timeout"))
			}
			if check.Errors != 0 {
				counts = append(counts, plural(check.Errors, "error"))
			}
			fmt.Fprintf(&text, "  %s  %s of %s  evidence %s\n", qualityCheckName(check), strings.Join(counts, " and "),
				plural(check.Attempts, "attempt"), qualityEvidence(check))
		}
	}
	fmt.Fprintf(&text, "Summary: %d flaky, %d unconfirmed, %d without outcome, %d consistent.\n",
		quality.Counts[project.QualityFlaky], quality.Counts[project.QualityUnconfirmed], quality.Counts[project.QualityNoOutcome], quality.Counts[project.QualityConsistent])
	if quality.Counts[project.QualityFlaky]+quality.Counts[project.QualityUnconfirmed] != 0 {
		fmt.Fprintln(&text, "Inspect the attempts with vt history <id>.")
	}
	_, err = io.WriteString(out, text.String())
	return err
}

func qualityCheckName(check project.QualityCheck) string {
	name := fmt.Sprintf("%s / %s [%s] at %s", check.Requirement, check.Criterion, check.Profile, shortRevision(check.Revision))
	if check.Contexts > 1 {
		name += fmt.Sprintf(" in context %s (%d contexts)", check.Context[:7], check.Contexts)
	}
	return name
}

func qualityEvidence(check project.QualityCheck) string {
	parts := make([]string, len(check.Evidence))
	for i, attempt := range check.Evidence {
		parts[i] = fmt.Sprintf("%d %s", attempt.ID, project.ResultLabel(attempt.Result, attempt.FailureKind))
	}
	return strings.Join(parts, ", ")
}

func shortRevision(revision string) string {
	if len(revision) > 9 {
		return revision[:9]
	}
	return revision
}

func scopeName(change project.ScopeChange) string {
	if change.Criterion == "" {
		return change.Requirement
	}
	return change.Requirement + "/" + change.Criterion
}
