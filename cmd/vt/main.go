package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"veritrellis/internal/localmcp"
	"veritrellis/internal/project"
	"veritrellis/internal/requirements"
)

var releaseVersion = "dev"
var releaseCommit = "unknown"

func main() {
	stops := []os.Signal{os.Interrupt, syscall.SIGTERM}
	// Closing the terminal must stop the running check too, unless nohup asked otherwise.
	if !signal.Ignored(syscall.SIGHUP) {
		stops = append(stops, syscall.SIGHUP)
	}
	ctx, stop := signal.NotifyContext(context.Background(), stops...)
	err := run(ctx, os.Args[1:], os.Getwd, visibleText{os.Stdout})
	if err != nil && ctx.Err() != nil {
		// What failed after the interruption, such as reading Git, is not the cause.
		err = errors.New("interrupted before finishing")
	}
	stop()
	if errors.Is(err, errGateIncomplete) || errors.Is(err, errReleaseIncomplete) {
		os.Exit(2)
	}
	if errors.Is(err, errGateFailed) || errors.Is(err, errReleaseRejected) {
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(visibleText{os.Stderr}, "vt:", err)
		if len(os.Args) > 1 && (os.Args[1] == "gate" || os.Args[1] == "release") {
			os.Exit(3)
		}
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getwd func() (string, error), out io.Writer) error {
	if len(args) == 1 && args[0] == "--version" {
		_, err := fmt.Fprintf(out, "vt %s (%s)\n", releaseVersion, releaseCommit)
		return err
	}
	if len(args) == 0 || (len(args) == 1 && (args[0] == "--help" || args[0] == "-h")) {
		_, err := fmt.Fprintln(out, "Usage: vt init | vt mcp serve [--project <path>] | vt integrate [--agent <name>]... [--force] [--check] | vt scan | vt requirements import [--apply] | vt requirement [--format text|json] <id> | vt history [--format text|json] <requirement-id> | vt history doctor --security [--format text|json] | vt history stats [--format text|json] | vt history status [--format text|json] | vt history --trend [--limit n] [--format text|json] | vt history --flaky [--all] [--format text|json] | vt status [--format text|json] | vt gate --policy <file> [--base <revision>] [--format text|json] | "+releaseUsage+" | vt badges --output <directory> [--format svg|json|all] [--base <revision>] [--policy <file>] [--report-url <url>] | vt report [--format markdown|json|html] [--base <revision>] [--pilots <file>] [--trend <n>] | vt diff [--base <revision>] [--format text|json] | vt verify --all [--isolated] (--dry-run [--format text|json] | --approve <digest>) | vt verify --changed [--isolated] [--base <revision>] [--explicit-only] (--dry-run [--format text|json] | --approve <digest>) | vt verify --requirement <id> --criterion <id> [--profile <name>] (--dry-run [--format text|json] | --approve <digest>) | "+profilesUsage+" | "+migrateUsage+" | "+suggestUsage+" | vt requests [--all] [--format text|json] | vt requests --id <id> [--approve <digest> [--author <name>] | --reject] [--format text|json] | vt evidence add-manual --requirement <id> --criterion <id> --author <name> --result passed|failed --description <text> | vt evidence export --output <file> [--revision <revision>] [--key-env <name>] | vt evidence import [--dry-run] <bundle> | vt evidence keygen --output <file>")
		return err
	}
	if args[0] == "mcp" {
		if len(args) < 2 || args[1] != "serve" {
			return errors.New("use vt mcp serve [--project <path>]")
		}
		flags := flag.NewFlagSet("vt mcp serve", flag.ContinueOnError)
		flags.SetOutput(os.Stderr)
		root := flags.String("project", "", "VeriTrellis project directory (default: working directory)")
		if err := flags.Parse(args[2:]); err != nil {
			return err
		}
		if flags.NArg() != 0 {
			return errors.New("use vt mcp serve [--project <path>]")
		}
		return localmcp.Serve(ctx, *root, releaseVersion)
	}

	root, err := getwd()
	if err != nil {
		return err
	}
	switch {
	case args[0] == "integrate":
		return integrate(root, args[1:], out)
	case args[0] == "badges":
		return showBadges(ctx, root, args[1:], out)
	case args[0] == "report":
		return showReport(ctx, root, args[1:], out)
	case args[0] == "gate":
		return showGate(ctx, root, args[1:], out)
	case len(args) > 1 && args[0] == "release" && args[1] == "verify":
		return verifyRelease(ctx, root, args[2:], out)
	case len(args) > 1 && args[0] == "profiles" && args[1] == "discover":
		return discoverProfiles(ctx, root, args[2:], out)
	case len(args) > 1 && args[0] == "profiles" && args[1] == "migrate":
		return migrateProfiles(ctx, root, args[2:], out)
	case args[0] == "suggest":
		return suggestTests(ctx, root, args[1:], out)
	case args[0] == "requests":
		return handleRequests(ctx, root, args[1:], out)
	case args[0] == "history":
		return showHistory(ctx, root, args[1:], out)
	case args[0] == "diff":
		return showDiff(ctx, root, args[1:], out)
	case len(args) > 1 && args[0] == "evidence" && args[1] == "add-manual":
		return addManualEvidence(ctx, root, args[2:], out)
	case len(args) > 1 && args[0] == "evidence" && args[1] == "export":
		return exportEvidence(ctx, root, args[2:], out)
	case len(args) > 1 && args[0] == "evidence" && args[1] == "import":
		return importEvidence(ctx, root, args[2:], out)
	case len(args) > 1 && args[0] == "evidence" && args[1] == "keygen":
		return generateSigningKey(root, args[2:], out)
	case args[0] == "status":
		return showStatus(ctx, root, args[1:], out)
	case args[0] == "verify":
		return verify(ctx, root, args[1:], out)
	case len(args) == 1 && args[0] == "init":
		return initialize(ctx, root, out)
	case len(args) == 1 && args[0] == "scan":
		items, automatic, err := project.ScanRequirements(root)
		if err != nil {
			return err
		}
		warned := false
		for _, item := range items {
			// Spec Kitty also accepts the legacy Spec Kit grammar.
			if automatic && !warned && item.Format == requirements.FormatSpecKit {
				if _, err := fmt.Fprintln(out, "Ambiguous format: Spec Kit files also match Spec Kitty. Using Spec Kit by default. Set paths.importer to override."); err != nil {
					return err
				}
				warned = true
			}
			if err := printRequirement(out, item.Format, item); err != nil {
				return err
			}
		}
		_, err = fmt.Fprintln(out, "Importable requirements:", len(items))
		return err
	case args[0] == "requirement":
		return showRequirement(ctx, root, args[1:], out)
	case (len(args) == 2 || len(args) == 3 && args[2] == "--apply") && args[0] == "requirements" && args[1] == "import":
		apply := len(args) == 3
		err := project.ImportRequirements(ctx, root, apply, func(plan []project.ImportEntry) error {
			if len(plan) == 0 {
				_, err := fmt.Fprintln(out, "No requirements found. Check paths.specifications in veritrellis.toml.")
				return err
			}
			for _, entry := range plan {
				if err := printRequirement(out, entry.Action, entry.Requirement); err != nil {
					return err
				}
				if entry.MovedFrom != "" {
					if _, err := fmt.Fprintln(out, "  Moved from "+entry.MovedFrom); err != nil {
						return err
					}
				}
				if entry.Conflict != "" {
					if _, err := fmt.Fprintln(out, "  "+entry.Conflict); err != nil {
						return err
					}
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
		if apply {
			_, err = fmt.Fprintln(out, "Requirements import applied.")
		} else {
			_, err = fmt.Fprintln(out, "Preview only. Use vt requirements import --apply to import.")
		}
		return err
	default:
		return errors.New("unknown command (see vt --help)")
	}
}

func printDetails(out io.Writer, item project.RequirementDetails) error {
	var report strings.Builder
	fmt.Fprintf(&report, "Requirement: %s %s\nSource: %s:%d\n", item.ID, item.Title, item.Source, item.Line)
	if item.MappingID() != item.ID {
		fmt.Fprintln(&report, "ID in mapping files:", item.MappingID())
	}
	if item.Body != "" {
		fmt.Fprintln(&report, item.Body)
	}
	for _, link := range item.Tests {
		fmt.Fprintf(&report, "Requirement test link: %s (%s)\n", link.Selector, link.Source)
	}
	for _, file := range item.Files {
		fmt.Fprintln(&report, "Mapped file:", file)
	}
	writeTaskLinks(&report, item.Tasks, "", false)
	for _, criterion := range item.Criteria {
		fmt.Fprintf(&report, "\nCriterion: %s %s (%s:%d)\n", criterion.ID, criterion.Title, item.Source, criterion.Line)
		if criterion.MappingID() != criterion.ID {
			fmt.Fprintln(&report, "ID in mapping files:", criterion.MappingID())
		}
		if criterion.Body != "" {
			fmt.Fprintln(&report, criterion.Body)
		}
		if len(criterion.ManualSources) > 0 {
			fmt.Fprintln(&report, "Manual review required:", strings.Join(criterion.ManualSources, ", "))
		} else if len(criterion.Tests) == 0 {
			fmt.Fprintln(&report, "Mapped tests: none")
		}
		for _, link := range criterion.Tests {
			fmt.Fprintf(&report, "Mapped test: %s (%s)\n", link.Selector, link.Source)
		}
		for _, file := range criterion.Files {
			fmt.Fprintln(&report, "Mapped file:", file)
		}
		writeTaskLinks(&report, criterion.Tasks, "", false)
		for _, evidence := range criterion.Evidence {
			fmt.Fprintf(&report, "Historical evidence %d: %s %s at commit %s (%s)\n",
				evidence.ID, project.ResultLabel(evidence.Result, evidence.FailureKind), evidence.Selector, evidence.Revision, evidence.Recorded)
		}
		for _, evidence := range criterion.ManualEvidence {
			fmt.Fprintf(&report, "Historical manual review %d: %s by %s at commit %s (%s)\n%s\n",
				evidence.ID, evidence.Result, evidence.Author, evidence.Revision, evidence.Recorded, evidence.Description)
		}
	}
	_, err := io.WriteString(out, report.String())
	return err
}

func verify(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt verify", flag.ContinueOnError)
	flags.SetOutput(out)
	requirement := flags.String("requirement", "", "imported requirement ID")
	criterion := flags.String("criterion", "", "imported criterion ID")
	profile := flags.String("profile", "", "configured verification profile")
	dryRun := flags.Bool("dry-run", false, "show the execution plan without running it")
	format := flags.String("format", "text", "preview format: text or json")
	approval := flags.String("approve", "", "approve the plan with the digest shown by --dry-run")
	changed := flags.Bool("changed", false, "select checks affected by changed files")
	explicitOnly := flags.Bool("explicit-only", false, "with --changed, skip checks inferred through impact.graph")
	all := flags.Bool("all", false, "select all configured automated checks")
	isolated := flags.Bool("isolated", false, "run the cases of a batch separately instead of in groups")
	base := flags.String("base", "", "base revision for --changed")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *dryRun && *approval != "" {
		return errors.New("use --dry-run or --approve <digest>")
	}
	if *format != "text" && (*format != "json" || !*dryRun) {
		return errors.New("use --dry-run --format text|json for a verification preview")
	}
	if *all {
		if *changed || *explicitOnly || *base != "" || *requirement != "" || *criterion != "" || *profile != "" {
			return errors.New("--all cannot be combined with --changed, --explicit-only, --base, --requirement, --criterion or --profile")
		}
		return verifyAll(ctx, root, *approval, *dryRun, *isolated, *format, out)
	}
	if *changed {
		if *requirement != "" || *criterion != "" || *profile != "" {
			return errors.New("--changed selects checks without --requirement, --criterion or --profile")
		}
		return verifyChanged(ctx, root, *base, *approval, *dryRun, *explicitOnly, *isolated, *format, out)
	}
	if *isolated {
		return errors.New("--isolated requires --all or --changed")
	}
	if *requirement == "" || *criterion == "" || *base != "" || *explicitOnly {
		return errors.New("select a requirement and criterion, then use --dry-run or --approve <digest>")
	}
	plan, err := project.PrepareVerification(ctx, root, *requirement, *criterion, *profile)
	if err != nil {
		return err
	}
	if *dryRun {
		if *format == "json" {
			return writeVerificationPreview(out, []project.VerificationPlan{plan}, nil, plan.Approval, "")
		}
		format := plan.ResultFormat
		if plan.MinimumSeverity != "" {
			format += " (fails at " + plan.MinimumSeverity + " or above)"
		}
		if plan.MinimumScore != 0 {
			format += fmt.Sprintf(" (passes at a score of %d%% or more)", plan.MinimumScore)
		}
		_, err := fmt.Fprintf(out, "Project: %s\nCommit: %s\nCriterion: %s / %s\nProfile: %s\nTest: %s\nCommand: %q\nResult format: %s\nTimeout: %d seconds\nExecution: %s\nApproval: %s\n",
			plan.Root, plan.Revision, plan.Requirement, plan.Criterion, plan.Profile, plan.Selector, plan.DisplayCommand(), format, plan.TimeoutSeconds, executionDescription(plan), plan.Approval)
		return err
	}
	result, err := project.ExecuteVerification(ctx, plan, *approval)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "Result: %s\nCommit: %s\nEvidence: %d\n", project.ResultLabel(result.Outcome, result.FailureKind), plan.Revision, result.ID); err != nil {
		return err
	}
	if err := writeFindings(out, result, ""); err != nil {
		return err
	}
	if result.Outcome != "PASSED" {
		return fmt.Errorf("verification ended with %s", result.Outcome)
	}
	return nil
}

func printRequirement(out io.Writer, action string, item requirements.Requirement) error {
	if _, err := fmt.Fprintf(out, "%s %s (%s:%d)\n", action, itemLabel(item.Item), item.Source, item.Line); err != nil {
		return err
	}
	for _, criterion := range item.Criteria {
		if _, err := fmt.Fprintf(out, "  Scenario: %s (%s:%d)\n", itemLabel(criterion), item.Source, criterion.Line); err != nil {
			return err
		}
	}
	return nil
}

func itemLabel(item requirements.Item) string {
	if item.ExternalID == "" {
		return item.Title
	}
	return item.ExternalID + " " + item.Title
}

func initialize(ctx context.Context, root string, out io.Writer) error {
	result, err := project.Initialize(ctx, root)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Project:", result.Name)
	if result.GitRoot != "" {
		fmt.Fprintln(out, "Git:", result.GitRoot)
	} else {
		fmt.Fprintln(out, "Git: not detected")
	}
	for _, path := range result.Specifications {
		fmt.Fprintln(out, "Specification:", path)
	}
	for _, framework := range result.Frameworks {
		fmt.Fprintln(out, "Test framework:", framework)
	}
	fmt.Fprintln(out, "Configuration:", project.ConfigFile)
	_, err = fmt.Fprintln(out, "Database:", result.Database)
	return err
}
