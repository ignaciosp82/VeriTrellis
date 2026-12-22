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

const suggestUsage = "vt suggest [--requirement <id>] [--criterion <id>] [--limit <n>] [--format text|json] | vt suggest --requirement <id> --criterion <id> --selector <selector> [--approve <digest> | --dismiss] [--format text|json]"

func suggestTests(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt suggest", flag.ContinueOnError)
	flags.SetOutput(out)
	requirement := flags.String("requirement", "", "imported requirement ID")
	criterion := flags.String("criterion", "", "criterion of the requirement")
	limit := flags.Int("limit", 3, "suggestions per criterion, from 1 to 50")
	selector := flags.String("selector", "", "suggested test to review")
	approve := flags.String("approve", "", "approval digest of the reviewed suggestion")
	dismiss := flags.Bool("dismiss", false, "record that the test does not verify the criterion")
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	set := map[string]bool{}
	flags.Visit(func(item *flag.Flag) { set[item.Name] = true })
	switch {
	case flags.NArg() != 0:
		return errors.New("unexpected positional argument to vt suggest")
	case *format != "text" && *format != "json":
		return errors.New("format must be text or json")
	case *limit < 1 || *limit > 50:
		return errors.New("limit must be between 1 and 50")
	case *criterion != "" && *requirement == "", set["selector"] && *criterion == "", (set["approve"] || *dismiss) && !set["selector"],
		set["approve"] && *dismiss, set["selector"] && set["limit"]:
		return errors.New("use " + suggestUsage)
	case !set["selector"]:
		return listSuggestions(ctx, root, project.SuggestionFilter{Requirement: *requirement, Criterion: *criterion, Limit: *limit}, *format, out)
	}
	plan, err := project.PrepareSuggestion(ctx, root, *requirement, *criterion, *selector)
	if err != nil {
		return err
	}
	var decided project.AgentRequest
	switch {
	case *dismiss:
		decided, err = plan.Dismiss(ctx)
	case set["approve"]:
		decided, err = plan.Accept(ctx, *approve)
	default:
		return reviewSuggestion(out, plan, *requirement, *criterion, *format)
	}
	if err != nil {
		return err
	}
	if *format == "json" {
		return json.NewEncoder(out).Encode(decided)
	}
	if *dismiss {
		_, err = fmt.Fprintf(out, "Dismissed: %s / %s %q\nDecision: %s\n", *requirement, *criterion, *selector, decided.ID)
	} else {
		_, err = fmt.Fprintf(out, "Linked: %s / %s %q\nChanged: %s\nDecision: %s\nReview and commit the mapping file, then verify the criterion.\n",
			*requirement, *criterion, *selector, decided.Mapping.File, decided.ID)
	}
	return err
}

func listSuggestions(ctx context.Context, root string, filter project.SuggestionFilter, format string, out io.Writer) error {
	criteria, err := project.SuggestTests(ctx, root, filter)
	if err != nil {
		return err
	}
	if format == "json" {
		return json.NewEncoder(out).Encode(struct {
			Criteria []project.CriterionSuggestions `json:"criteria"`
		}{criteria})
	}
	suggested := 0
	for _, item := range criteria {
		if _, err := fmt.Fprintf(out, "%s / %s %s\n", item.Requirement, item.Criterion, item.Title); err != nil {
			return err
		}
		if len(item.Suggestions) == 0 {
			line := "  No local test matches"
			if item.Dismissed != 0 {
				line = "  No other local test matches, " + plural(item.Dismissed, "suggestion") + " dismissed"
			}
			if _, err := fmt.Fprintln(out, line); err != nil {
				return err
			}
			continue
		}
		suggested++
		for _, suggestion := range item.Suggestions {
			if err := printSuggestion(out, "  ", suggestion); err != nil {
				return err
			}
		}
	}
	_, err = fmt.Fprintf(out, "Criteria without tests: %d, with suggestions: %d\n", len(criteria), suggested)
	return err
}

func printSuggestion(out io.Writer, prefix string, suggestion project.SuggestedTest) error {
	profiles := "no profile"
	if len(suggestion.Profiles) != 0 {
		profiles = "profile " + strings.Join(suggestion.Profiles, ", ")
	}
	_, err := fmt.Fprintf(out, "%s%3d%% %s (%s)\n%s     %s\n", prefix, suggestion.Score, suggestion.Selector, profiles, prefix, suggestion.Rationale)
	return err
}

func reviewSuggestion(out io.Writer, plan project.SuggestionPlan, requirement, criterion, format string) error {
	if format == "json" {
		return json.NewEncoder(out).Encode(struct {
			Requirement string                `json:"requirement"`
			Criterion   string                `json:"criterion"`
			Suggestion  project.SuggestedTest `json:"suggestion"`
			Diff        string                `json:"diff"`
			Approval    string                `json:"approval"`
		}{requirement, criterion, plan.Suggestion, plan.Diff(), plan.Approval()})
	}
	if _, err := fmt.Fprintf(out, "%s / %s\n", requirement, criterion); err != nil {
		return err
	}
	if err := printSuggestion(out, "  ", plan.Suggestion); err != nil {
		return err
	}
	_, err := fmt.Fprintf(out, "Source: %s\n%sApproval: %s\n", plan.Suggestion.Source, plan.Diff(), plan.Approval())
	return err
}
