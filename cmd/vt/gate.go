package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"veritrellis/internal/project"
)

var errGateFailed = errors.New("quality gate failed")
var errGateIncomplete = errors.New("quality gate indeterminate")

func showGate(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt gate", flag.ContinueOnError)
	flags.SetOutput(out)
	path := flags.String("policy", "", "TOML policy path")
	base := flags.String("base", "", "comparison revision")
	format := flags.String("format", "text", "text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *path == "" || (*format != "text" && *format != "json") {
		return errors.New("use vt gate --policy <file> [--base <revision>] [--format text|json]")
	}
	file, err := os.Open(*path)
	if err != nil {
		return err
	}
	defer file.Close()
	policy, err := project.ReadGatePolicy(file)
	if err != nil {
		return err
	}
	report, err := project.GenerateGateReport(ctx, root, *base)
	if err != nil {
		return err
	}
	decision := policy.Evaluate(report, *base != "", time.Now())
	if *format == "json" {
		if err := json.NewEncoder(out).Encode(decision); err != nil {
			return err
		}
	} else {
		fmt.Fprintln(out, decision.Result, decision.Revision)
		for _, rule := range decision.Rules {
			observed := "unknown"
			if rule.Observed != nil {
				observed = fmt.Sprint(*rule.Observed)
			}
			fmt.Fprintf(out, "%s %s observed=%s threshold=%d %s\n", rule.Name, rule.Result, observed, rule.Threshold, rule.Reason)
			if e := rule.Exception; e != nil {
				fmt.Fprintf(out, "  waived=%t owner=%s expires=%s reason=%s\n", rule.Waived, e.Owner, e.Expires.Format(time.RFC3339), e.Reason)
			}
		}
	}
	switch decision.Result {
	case "FAILED":
		return errGateFailed
	case "INDETERMINATE":
		return errGateIncomplete
	}
	return nil
}
