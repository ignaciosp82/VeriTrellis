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

const migrateUsage = "vt profiles migrate [--keep <names>] [--change-arguments] [--approve <digest>] [--format text|json]"

func migrateProfiles(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt profiles migrate", flag.ContinueOnError)
	flags.SetOutput(out)
	keep := flags.String("keep", "", "comma-separated profiles to leave standalone")
	change := flags.Bool("change-arguments", false, "also migrate Go profiles whose package argument becomes an import path")
	approve := flags.String("approve", "", "migrate with the digest of the reviewed plan")
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *format != "text" && *format != "json" {
		return errors.New("use " + migrateUsage)
	}
	approving := false
	options := project.MigrationOptions{ChangeArguments: *change}
	flags.Visit(func(item *flag.Flag) {
		approving = approving || item.Name == "approve"
		if item.Name == "keep" {
			for name := range strings.SplitSeq(*keep, ",") {
				options.Keep = append(options.Keep, strings.TrimSpace(name))
			}
		}
	})
	plan, err := project.PlanProfileMigration(ctx, root, options)
	if err != nil {
		return err
	}
	// Repeating an applied migration finds nothing to do and succeeds.
	applied := approving && len(plan.Groups) != 0
	if applied {
		if err := plan.Apply(*approve); err != nil {
			return err
		}
	}
	if *format == "json" {
		approval := plan.Approval()
		if applied {
			approval = ""
		}
		return json.NewEncoder(out).Encode(struct {
			Groups []project.MigratedGroup `json:"groups"`
			Kept   []project.KeptProfile   `json:"kept"`
			Diff   string                  `json:"diff"`
			// MappingDiff is always empty: names and selectors do not change.
			MappingDiff string `json:"mapping_diff"`
			Approval    string `json:"approval"`
			Applied     bool   `json:"applied"`
		}{plan.Groups, plan.Kept, plan.Diff(), "", approval, applied})
	}
	var text strings.Builder
	same, changed := 0, 0
	for _, group := range plan.Groups {
		fmt.Fprintf(&text, "Group: %s (%s %q, %d seconds, %s)\n", group.Name, group.ResultFormat, group.Command, group.TimeoutSeconds, plural(len(group.Checks), "check"))
		for _, check := range group.Checks {
			fmt.Fprintf(&text, "  %s: %s", check.Name, check.Selector)
			if check.TimeoutSeconds != group.TimeoutSeconds {
				fmt.Fprintf(&text, ", %d seconds", check.TimeoutSeconds)
			}
			if check.ArgumentsChanged {
				changed++
				fmt.Fprintf(&text, "\n    Argument: %s becomes %s", check.Before[len(check.Before)-1], check.After[len(check.After)-1])
			} else {
				same++
			}
			fmt.Fprintln(&text)
		}
	}
	for _, item := range plan.Kept {
		fmt.Fprintf(&text, "Kept: %s\n  %s.\n", item.Name, item.Reason)
	}
	switch {
	case applied:
		fmt.Fprintf(&text, "Changed: %s\nReview and commit it, then preview the checks with vt verify --all --dry-run.\n", project.ConfigFile)
	case len(plan.Groups) == 0:
		fmt.Fprintln(&text, "Nothing to migrate. No configuration change is proposed.")
	default:
		text.WriteString(plan.Diff())
		fmt.Fprintln(&text, "Mapping files: no change, because names and selectors stay the same.")
		if same > 0 {
			fmt.Fprintf(&text, "Same plan: %s. Earlier evidence stays comparable.\n", plural(same, "check"))
		}
		if changed > 0 {
			fmt.Fprintf(&text, "Changed arguments: %s. Earlier evidence stays in vt history, but comparisons with a base before this change show no base evidence for them.\n", plural(changed, "check"))
		}
		fmt.Fprintf(&text, "Approval: %s\n", plan.Approval())
	}
	_, err = io.WriteString(out, text.String())
	return err
}
