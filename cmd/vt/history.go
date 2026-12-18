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
	flags := flag.NewFlagSet("vt history", flag.ContinueOnError)
	flags.SetOutput(out)
	format := flags.String("format", "text", "output format: text or json")
	trend := flags.Bool("trend", false, "summarize verification across recent first-parent revisions")
	limit := flags.Int("limit", project.DefaultTrendLimit, "number of revisions in the trend")
	if err := flags.Parse(args); err != nil {
		return err
	}
	limitSet := false
	flags.Visit(func(f *flag.Flag) { limitSet = limitSet || f.Name == "limit" })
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
		return errors.New("use vt history [--format text|json] <requirement-id> or vt history --trend [--limit n]")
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
