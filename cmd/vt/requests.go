package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"veritrellis/internal/project"
)

func handleRequests(ctx context.Context, root string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("vt requests", flag.ContinueOnError)
	flags.SetOutput(out)
	all := flags.Bool("all", false, "include decided and stale requests")
	id := flags.String("id", "", "request to review")
	approve := flags.String("approve", "", "approval digest of the reviewed request")
	reject := flags.Bool("reject", false, "decline the request")
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil {
		return err
	}
	set := map[string]bool{}
	flags.Visit(func(item *flag.Flag) { set[item.Name] = true })
	switch {
	case flags.NArg() != 0:
		return errors.New("unexpected positional argument to vt requests")
	case *format != "text" && *format != "json":
		return errors.New("format must be text or json")
	case set["id"] && *all, (set["approve"] || *reject) && !set["id"], set["approve"] && *reject:
		return errors.New("use vt requests [--all] or vt requests --id <id> [--approve <digest> | --reject]")
	case !set["id"]:
		return listRequests(ctx, root, *all, *format, out)
	case *reject:
		if err := project.RejectRequest(ctx, root, *id); err != nil {
			return err
		}
		return showRequest(ctx, root, *id, *format, out)
	case set["approve"]:
		return approveRequest(ctx, root, *id, *approve, *format, out)
	default:
		return reviewRequest(ctx, root, *id, *format, out)
	}
}

func listRequests(ctx context.Context, root string, all bool, format string, out io.Writer) error {
	requests, err := project.ListAgentRequests(ctx, root, all)
	if err != nil {
		return err
	}
	if format == "json" {
		return json.NewEncoder(out).Encode(struct {
			Requests []project.AgentRequest `json:"requests"`
		}{requests})
	}
	for _, request := range requests {
		if err := printRequest(out, request); err != nil {
			return err
		}
	}
	if all {
		_, err = fmt.Fprintln(out, "Requests:", len(requests))
	} else {
		_, err = fmt.Fprintln(out, "Pending requests:", len(requests))
	}
	return err
}

func showRequest(ctx context.Context, root, id, format string, out io.Writer) error {
	request, err := project.ReadAgentRequest(ctx, root, id)
	if err != nil {
		return err
	}
	if format == "json" {
		return json.NewEncoder(out).Encode(request)
	}
	return printRequest(out, request)
}

// printRequest quotes the text that the agent supplied, so it can neither add
// lines to the output nor send control sequences to the terminal.
func printRequest(out io.Writer, request project.AgentRequest) error {
	_, err := fmt.Fprintf(out, "Request: %s\nKind: %s\nState: %s\nCommit: %s\nSelection: %s\nRequested: %s by %q (name reported by the client)\nReason: %q\n",
		request.ID, request.Kind, request.State, request.Revision, requestSelection(request), request.Requested, request.Client, request.Reason)
	if err != nil {
		return err
	}
	if request.Decided != "" {
		if _, err := fmt.Fprintln(out, "Decided:", request.Decided); err != nil {
			return err
		}
	}
	if request.Note != "" {
		if _, err := fmt.Fprintf(out, "Note: %q\n", request.Note); err != nil {
			return err
		}
	}
	for _, check := range request.Checks {
		if check.Result == "" {
			continue
		}
		if err := printCheckResult(out, check.Requirement, check.Criterion, check.Profile, check.Result, check.FailureKind, check.EvidenceID); err != nil {
			return err
		}
	}
	return nil
}

func requestSelection(request project.AgentRequest) string {
	selection := request.Requirement
	if request.Criterion != "" {
		selection += " / " + request.Criterion
	}
	if request.Profile != "" {
		selection += " [" + request.Profile + "]"
	}
	return selection
}

// reviewRequest shows a pending request with the exact checks of this
// workspace and the digest that approves them. Other requests are only shown.
func reviewRequest(ctx context.Context, root, id, format string, out io.Writer) error {
	request, err := project.ReadAgentRequest(ctx, root, id)
	if err != nil {
		return err
	}
	if request.State != project.RequestPending {
		return showRequest(ctx, root, id, format, out)
	}
	prepared, err := project.PrepareRequest(ctx, root, id)
	if err != nil {
		return err
	}
	if format == "json" {
		return json.NewEncoder(out).Encode(struct {
			Request  project.AgentRequest `json:"request"`
			Checks   []previewCheck       `json:"checks"`
			Approval string               `json:"approval"`
		}{prepared.Request, previewChecks(prepared.Plans), prepared.Approval()})
	}
	if err := printRequest(out, prepared.Request); err != nil {
		return err
	}
	if err := printSelectedChecks(out, prepared.Plans); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "Approval:", prepared.Approval())
	return err
}

func approveRequest(ctx context.Context, root, id, approval, format string, out io.Writer) error {
	prepared, err := project.PrepareRequest(ctx, root, id)
	if err != nil {
		return err
	}
	request, shared, err := prepared.Execute(ctx, approval, func(plan project.VerificationPlan, result project.VerificationResult) error {
		if format == "json" {
			return nil
		}
		if err := printCheckResult(out, plan.Requirement, plan.Criterion, plan.Profile, result.Outcome, result.FailureKind, result.ID); err != nil {
			return err
		}
		return writeFindings(out, result, "  ")
	})
	if err != nil {
		return err
	}
	if format == "json" {
		err = json.NewEncoder(out).Encode(request)
	} else {
		_, err = fmt.Fprintln(out, sharedRunSummary(shared, len(prepared.Plans)))
	}
	if err != nil {
		return err
	}
	failed := 0
	for _, check := range request.Checks {
		if check.Result != "PASSED" {
			failed++
		}
	}
	if failed != 0 {
		return fmt.Errorf("%d of %s did not pass", failed, plural(len(request.Checks), "requested check"))
	}
	return nil
}
