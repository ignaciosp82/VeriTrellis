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
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 || strings.TrimSpace(flags.Arg(0)) == "" || (*format != "text" && *format != "json") {
		return errors.New("use vt history [--format text|json] <requirement-id>")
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
		fmt.Fprintf(&text, "  %s", entry.Result)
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
