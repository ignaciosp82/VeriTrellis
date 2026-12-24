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

const profilesUsage = "vt profiles discover [--select <names>] [--image <id>] [--approve <digest>] [--format text|json]"

// nameList reads names separated by commas. A repeated flag adds more names.
type nameList []string

func (list *nameList) String() string { return strings.Join(*list, ",") }

func (list *nameList) Set(value string) error {
	for name := range strings.SplitSeq(value, ",") {
		*list = append(*list, strings.TrimSpace(name))
	}
	return nil
}

func discoverProfiles(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt profiles discover", flag.ContinueOnError)
	flags.SetOutput(out)
	var selected nameList
	flags.Var(&selected, "select", "comma-separated candidates to add, including ambiguous ones, repeatable")
	image := flags.String("image", "", "pinned image ID for the added groups in Docker mode")
	approve := flags.String("approve", "", "add the groups with the digest of the reviewed proposal")
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *format != "text" && *format != "json" {
		return errors.New("use " + profilesUsage)
	}
	approving := false
	options := project.DiscoveryOptions{Select: selected, Image: *image}
	flags.Visit(func(item *flag.Flag) { approving = approving || item.Name == "approve" })
	found, err := project.DiscoverProfiles(ctx, root, options)
	if err != nil {
		return err
	}
	// Without candidates the configuration already covers every test, so
	// repeating an approved command succeeds and changes nothing.
	applied := approving && len(found.Candidates) != 0
	if applied {
		if err := found.Apply(*approve); err != nil {
			return err
		}
	}
	if *format == "json" {
		approval := found.Approval()
		if applied {
			approval = ""
		}
		return json.NewEncoder(out).Encode(struct {
			Candidates  []project.ProfileCandidate `json:"candidates"`
			Unsupported []project.UnsupportedTests `json:"unsupported"`
			Blocked     string                     `json:"blocked,omitempty"`
			Diff        string                     `json:"diff"`
			Approval    string                     `json:"approval"`
			Applied     bool                       `json:"applied"`
		}{found.Candidates, found.Unsupported, found.Blocked, found.Diff(), approval, applied})
	}
	var text strings.Builder
	if applied {
		for _, item := range found.Candidates {
			if item.Selected {
				fmt.Fprintf(&text, "Added: %s (%s)\n", item.Name, item.MatchPrefix)
			}
		}
		fmt.Fprintf(&text, "Changed: %s\nReview and commit it, then preview checks with vt verify --dry-run.\n", project.ConfigFile)
		_, err = io.WriteString(out, text.String())
		return err
	}
	writeDiscovery(&text, found)
	_, err = io.WriteString(out, text.String())
	return err
}

func writeDiscovery(text *strings.Builder, found project.ProfileDiscovery) {
	for _, item := range found.Candidates {
		fmt.Fprintf(text, "Candidate: %s\n  Scope: %s\n  Runner: %s %q\n  Tests: %d, such as %s\n  Found in: %s\n",
			item.Name, item.MatchPrefix, item.ResultFormat, item.Command, item.Tests, item.Example, strings.Join(item.Evidence, ", "))
		for _, note := range item.Notes {
			fmt.Fprintf(text, "  Note: %s.\n", note)
		}
		for _, doubt := range item.Ambiguities {
			fmt.Fprintf(text, "  Ambiguous: %s.\n", doubt)
		}
		if !item.Selected {
			fmt.Fprintf(text, "  Not selected. Add it with --select %s\n", item.Name)
		}
	}
	for _, item := range found.Unsupported {
		fmt.Fprintf(text, "Not supported: %s\n  %s.\n", item.Source, item.Reason)
	}
	switch {
	case len(found.Candidates) == 0:
		fmt.Fprintln(text, "No new profiles. No configuration change is proposed.")
	case found.Blocked != "":
		fmt.Fprintf(text, "Blocked: %s.\n", found.Blocked)
	case found.Approval() == "":
		fmt.Fprintln(text, "No candidate is selected. No configuration change is proposed.")
	default:
		fmt.Fprintf(text, "%sApproval: %s\n", found.Diff(), found.Approval())
	}
}
