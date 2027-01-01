package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"veritrellis/internal/project"
)

func showHistoryDiagnostics(ctx context.Context, root, verb string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt history "+verb, flag.ContinueOnError)
	flags.SetOutput(out)
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || (*format != "json" && *format != "text") {
		return fmt.Errorf("use vt history %s [--format text|json]", verb)
	}
	d, err := project.ReadHistoryDiagnostics(ctx, root, verb == "stats")
	if err != nil {
		return err
	}
	if *format == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(d)
	}
	var text strings.Builder
	fmt.Fprintf(&text, "History provider: %s (schema %d)\nRuns: %d\nPartial runs: %d\n", d.Provider, d.SchemaVersion, d.Runs, d.PartialRuns)
	fmt.Fprintln(&text, "Synchronization: unsupported\nPending records: unknown")
	if d.HistoryStorage != nil {
		fmt.Fprintf(&text, "Definitions: %d\nDefinition references: %d\nFacts: %d\n", d.Definitions, d.DefinitionReferences, d.Facts)
		fmt.Fprintf(&text, "Logical bytes: %d\nDeduplication saved bytes: %d\nCompression saved bytes: %d\nStored bytes: %d\nDatabase bytes (all projects): %d\n", d.LogicalBytes, d.DeduplicationSavedBytes, d.CompressionSavedBytes, d.StoredBytes, d.DatabaseBytes)
	}
	_, err = io.WriteString(out, text.String())
	return err
}

func showHistorySecurity(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt history doctor", flag.ContinueOnError)
	flags.SetOutput(out)
	security := flags.Bool("security", false, "inspect local history security controls")
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if !*security || flags.NArg() != 0 || (*format != "json" && *format != "text") {
		return fmt.Errorf("use vt history doctor --security [--format text|json]")
	}
	report, err := project.ReadHistorySecurity(ctx, root)
	if err != nil {
		return err
	}
	if *format == "json" {
		return json.NewEncoder(out).Encode(report)
	}
	var text strings.Builder
	fmt.Fprintf(&text, "History provider: %s\n", report.Provider)
	for _, control := range report.Controls {
		fmt.Fprintf(&text, "%s: %s\n", control.Name, control.Status)
	}
	_, err = io.WriteString(out, text.String())
	return err
}
