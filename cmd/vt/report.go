package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"veritrellis/internal/project"
)

func showReport(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt report", flag.ContinueOnError)
	flags.SetOutput(out)
	base := flags.String("base", "", "base revision")
	pilotPath := flags.String("pilots", "", "optional JSON array of CI pilot outcomes for HTML")
	format := flags.String("format", "markdown", "output format: markdown, json, or html")
	trendLimit := flags.Int("trend", 0, "HTML only: chart the verification trend over this many first-parent revisions")
	if err := flags.Parse(args); err != nil {
		return err
	}
	trendSet := false
	flags.Visit(func(f *flag.Flag) { trendSet = trendSet || f.Name == "trend" })
	if flags.NArg() != 0 || ((*pilotPath != "" || trendSet) && *format != "html") || (*format != "markdown" && *format != "json" && *format != "html") {
		return errors.New("use vt report [--format markdown|json|html] [--base <revision>] [--pilots <file>] [--trend <n>]")
	}
	if trendSet && (*trendLimit < 1 || *trendLimit > project.MaxTrendLimit) {
		return fmt.Errorf("--trend must be between 1 and %d", project.MaxTrendLimit)
	}
	report, err := project.GenerateReport(ctx, root, *base)
	if err != nil {
		return err
	}
	if *format == "json" {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(report)
	}
	if *format == "html" {
		var pilots []pilotResult
		if *pilotPath != "" {
			raw, err := os.ReadFile(*pilotPath)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(raw, &pilots); err != nil {
				return err
			}
			if pilots == nil {
				return errors.New("expected a JSON array of pilot results")
			}
			for _, p := range pilots {
				if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Result) == "" {
					return errors.New("each pilot requires a title and result")
				}
			}
		}
		var trend *project.VerificationTrend
		if trendSet {
			// The chart reads the same trend as vt history --trend, so both show the same values.
			value, err := project.ReadVerificationTrend(ctx, root, *trendLimit)
			if err != nil {
				return fmt.Errorf("verification trend: %w", err)
			}
			trend = &value
		}
		return writeHTMLReport(out, report, pilots, trend)
	}
	return writeMarkdownReport(out, report)
}

var markdownText = strings.NewReplacer(
	"&", "&amp;", "<", "&lt;", ">", "&gt;", "|", "&#124;", "`", "&#96;",
	"[", "&#91;", "]", "&#93;", "*", "&#42;", "_", "&#95;", "\\", "&#92;",
	"\r\n", " ", "\r", " ", "\n", " ",
)

func writeMarkdownReport(out io.Writer, report project.VerificationReport) error {
	var doc strings.Builder
	fmt.Fprintf(&doc, "# VeriTrellis report: %s\n\n", markdownText.Replace(report.Project))
	if report.Revision != "" {
		fmt.Fprintf(&doc, "- Revision: %s\n", report.Revision)
	}
	if report.ContextIssue != "" {
		fmt.Fprintf(&doc, "- Verification context unavailable: %s\n", markdownText.Replace(report.ContextIssue))
	}
	fmt.Fprintf(&doc, "- Requirements: %d (%s)\n", len(report.Requirements), reportCounts(report.Summary.RequirementStates))
	fmt.Fprintf(&doc, "- Criteria: %s\n", reportCounts(report.Summary.CriterionStates))
	fmt.Fprintf(&doc, "- Automated criteria with mapped tests: %d of %d\n", report.Summary.MappedCriteria, report.Summary.AutomatedCriteria)
	fmt.Fprintf(&doc, "- Manual criteria: %d\n", report.Summary.ManualCriteria)
	fmt.Fprintf(&doc, "- Current test outcomes: %s\n", reportCounts(report.Summary.CurrentTestOutcomes))
	fmt.Fprintf(&doc, "- Evidence records: %d automated, %d manual\n", report.Summary.AutomatedEvidence, report.Summary.ManualEvidence)
	if report.Summary.LastEvidence != "" {
		fmt.Fprintf(&doc, "- Latest evidence: %s\n", report.Summary.LastEvidence)
	}
	if report.Evolution != nil {
		writeMarkdownEvolution(&doc, report.Evolution)
	}
	doc.WriteString("\n## Requirements and evidence\n")
	for _, requirement := range report.Requirements {
		fmt.Fprintf(&doc, "\n### %s %s\n\n%s · %s:%d\n", markdownText.Replace(requirement.ID),
			markdownText.Replace(requirement.Title), requirement.State, markdownText.Replace(requirement.Source), requirement.Line)
		if requirement.Body != "" {
			fmt.Fprintf(&doc, "\n%s\n", markdownText.Replace(requirement.Body))
		}
		writeMarkdownTraceability(&doc, requirement.Files, requirement.Tasks)
		for _, criterion := range requirement.Criteria {
			fmt.Fprintf(&doc, "\n#### %s %s\n\n%s · %s:%d\n", markdownText.Replace(criterion.ID),
				markdownText.Replace(criterion.Title), criterion.State, markdownText.Replace(requirement.Source), criterion.Line)
			if criterion.Body != "" {
				fmt.Fprintf(&doc, "\n%s\n", markdownText.Replace(criterion.Body))
			}
			writeMarkdownTraceability(&doc, criterion.Files, criterion.Tasks)
			if criterion.Manual && criterion.ManualReview == nil {
				doc.WriteString("\nManual review pending.\n")
			} else if !criterion.Manual && len(criterion.Checks) == 0 {
				doc.WriteString("\nNo mapped tests.\n")
			}
			for _, check := range criterion.Checks {
				fmt.Fprintf(&doc, "\n- %s %s\n", check.State, markdownText.Replace(check.Selector))
			}
			writeCriterionEvidence(&doc, criterion)
		}
	}
	doc.WriteString("\n## Regression comparison\n\n")
	if comparison := report.Comparison; comparison != nil {
		fmt.Fprintf(&doc, "Base: %s · Head: %s\n\n", comparison.Base, comparison.Head)
		fmt.Fprintf(&doc, "- Confirmed regressions: %d\n- Blocked checks: %d\n", report.Summary.ConfirmedRegressions, report.Summary.BlockedChecks)
		for _, file := range comparison.Files {
			fmt.Fprintf(&doc, "- Changed file: %s %s\n", markdownText.Replace(file.Change), markdownText.Replace(file.Path))
		}
		if comparison.ImpactIssue != "" {
			fmt.Fprintf(&doc, "- Dependency graph not used: %s\n", markdownText.Replace(comparison.ImpactIssue))
		}
		for _, warning := range comparison.ImpactWarnings {
			fmt.Fprintf(&doc, "- Dependency graph warning: %s\n", markdownText.Replace(warning))
		}
		for _, path := range comparison.Unknown {
			fmt.Fprintf(&doc, "- Unknown impact: %s", markdownText.Replace(path))
			if reason := comparison.UnknownReasons[path]; reason != "" {
				fmt.Fprintf(&doc, " (%s)", strings.ReplaceAll(reason, "_", " "))
			}
			doc.WriteString("\n")
		}
		for _, id := range comparison.Affected {
			fmt.Fprintf(&doc, "- Potentially affected: %s\n", markdownText.Replace(id))
		}
		for _, inferred := range comparison.Inferred {
			fmt.Fprintf(&doc, "- Inferred: %s / %s via %s\n", markdownText.Replace(inferred.Requirement),
				markdownText.Replace(inferred.Criterion), markdownText.Replace(impactChain(inferred.Path)))
		}
		for _, removal := range comparison.Removed {
			fmt.Fprintf(&doc, "- %s\n", markdownText.Replace(removal.String()))
		}
		if len(comparison.Checks) > 0 {
			doc.WriteString("\n| Requirement | Criterion | Check | Profile | State | Base evidence | Head evidence | Reason |\n|---|---|---|---|---|---|---|---|\n")
			for _, check := range comparison.Checks {
				fmt.Fprintf(&doc, "| %s | %s | %s | %s | %s | %s | %s | %s |\n",
					markdownText.Replace(check.Requirement), markdownText.Replace(check.Criterion), markdownText.Replace(check.Selector),
					markdownText.Replace(check.Profile), check.State, reportEvidenceID(check.BaseEvidence),
					reportEvidenceID(check.HeadEvidence), markdownText.Replace(check.Reason))
			}
		}
	} else {
		fmt.Fprintf(&doc, "Comparison unavailable: %s\n", markdownText.Replace(report.ComparisonIssue))
	}
	if len(report.Actions) > 0 {
		doc.WriteString("\n## Actions\n\n")
		for _, action := range report.Actions {
			fmt.Fprintln(&doc, "-", action)
		}
	}
	_, err := io.WriteString(out, doc.String())
	return err
}

func writeMarkdownTraceability(doc *strings.Builder, files []string, tasks []project.TaskLink) {
	if len(files)+len(tasks) == 0 {
		return
	}
	doc.WriteByte('\n')
	for _, file := range files {
		fmt.Fprintln(doc, "- Mapped file:", markdownText.Replace(file))
	}
	writeTaskLinks(doc, tasks, "- ", true)
}

func writeTaskLinks(out *strings.Builder, tasks []project.TaskLink, prefix string, markdown bool) {
	escape := func(value string) string {
		if markdown {
			return markdownText.Replace(value)
		}
		return value
	}
	for _, task := range tasks {
		fmt.Fprintf(out, "%sTask: %s %s (declared in %s, linked from %s)\n", prefix,
			escape(task.ID), escape(task.Title), escape(task.DeclaredIn), escape(strings.Join(task.LinkedFrom, ", ")))
		childPrefix := "  "
		if markdown {
			childPrefix = "  - "
		}
		if task.Source != "" {
			fmt.Fprintf(out, "%sTask source: %s\n", childPrefix, escape(task.Source))
		}
		for _, file := range task.Files {
			fmt.Fprintf(out, "%sImplementation file: %s\n", childPrefix, escape(file))
		}
	}
}

func writeCriterionEvidence(doc *strings.Builder, criterion project.ReportCriterion) {
	if len(criterion.Evidence) > 0 {
		doc.WriteString("\n| Evidence | Context | Result | Revision | Selector | Profile | Recorded | Duration (ms) | Exit code |\n|---|---|---|---|---|---|---|---|---|\n")
		for _, evidence := range criterion.Evidence {
			code := "—"
			if evidence.ExitCode != nil {
				code = strconv.Itoa(*evidence.ExitCode)
			}
			fmt.Fprintf(doc, "| <a id=\"%s\"></a>%d | %s | %s | %s | %s | %s | %s | %d | %s |\n", evidence.Anchor, evidence.ID,
				evidenceContext(evidence.Current), project.ResultLabel(evidence.Result, evidence.FailureKind), evidence.Revision, markdownText.Replace(evidence.Selector),
				markdownText.Replace(evidence.Profile), evidence.RecordedAt, evidence.DurationMS, code)
		}
		for _, evidence := range criterion.Evidence {
			lines := append(project.ScanLines(evidence.Scan), project.MutationLines(evidence.Mutation)...)
			for i, line := range lines {
				if i == 0 {
					fmt.Fprintf(doc, "\nEvidence %d · %s\n\n", evidence.ID, markdownText.Replace(line))
				} else {
					fmt.Fprintf(doc, "- %s\n", markdownText.Replace(line))
				}
			}
		}
	}
	if len(criterion.ManualHistory) > 0 {
		doc.WriteString("\n| Review | Context | Result | Revision | Author | Recorded | Description |\n|---|---|---|---|---|---|---|\n")
		for _, review := range criterion.ManualHistory {
			fmt.Fprintf(doc, "| <a id=\"%s\"></a>%d | %s | %s | %s | %s | %s | %s |\n", review.Anchor, review.ID, evidenceContext(review.Current),
				review.Result, review.Revision, markdownText.Replace(review.Author), review.Recorded, markdownText.Replace(review.Description))
		}
	}
}

func writeMarkdownEvolution(doc *strings.Builder, evolution *project.ReportEvolution) {
	fmt.Fprintf(doc, "\n## Verification evolution\n\nBase: %s · Head: %s\n\n", evolution.Base, evolution.Head)
	if len(evolution.Requirements) == 0 {
		doc.WriteString("No outcome changes or evidence gaps.\n")
		return
	}
	fmt.Fprintln(doc, reportCounts(evolution.Counts))
	for _, requirement := range evolution.Requirements {
		fmt.Fprintf(doc, "\n### %s %s\n\n", markdownText.Replace(requirement.ID), markdownText.Replace(requirement.Title))
		doc.WriteString("| Criterion | Kind | Check | Profile | Change | Base evidence | Head evidence | Reason |\n|---|---|---|---|---|---|---|---|\n")
		for _, change := range requirement.Changes {
			fmt.Fprintf(doc, "| %s | %s | %s | %s | %s | %s | %s | %s |\n",
				markdownText.Replace(change.Criterion), change.Kind, markdownText.Replace(change.Selector), markdownText.Replace(change.Profile),
				change.State, markdownEvolutionLink(change.Base), markdownEvolutionLink(change.Head), markdownText.Replace(change.Reason))
		}
	}
}

func markdownEvolutionLink(evidence *project.EvolutionEvidenceRef) string {
	if evidence == nil {
		return "—"
	}
	return fmt.Sprintf("[%s #%d](%s)", evidence.Result, evidence.ID, evidence.Fragment)
}

func evidenceContext(current bool) string {
	if current {
		return "Current"
	}
	return "Historical"
}

func reportEvidenceID(id int64) string {
	if id == 0 {
		return "—"
	}
	return strconv.FormatInt(id, 10)
}

func reportCounts(counts map[string]int) string {
	var parts []string
	for _, name := range slices.Sorted(maps.Keys(counts)) {
		parts = append(parts, fmt.Sprintf("%s %d", name, counts[name]))
	}
	return strings.Join(parts, ", ")
}
