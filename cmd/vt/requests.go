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
	author := flags.String("author", "", "name of the person who confirms a manual review")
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
	case set["id"] && *all, (set["approve"] || *reject) && !set["id"], set["approve"] && *reject, set["author"] && !set["approve"]:
		return errors.New("use vt requests [--all] or vt requests --id <id> [--approve <digest> [--author <name>] | --reject]")
	case !set["id"]:
		return listRequests(ctx, root, *all, *format, out)
	case *reject:
		if err := project.RejectRequest(ctx, root, *id); err != nil {
			return err
		}
		return showRequest(ctx, root, *id, *format, out)
	case set["approve"]:
		return approveRequest(ctx, root, *id, *approve, *author, *format, out)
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
	if mapping := request.Mapping; mapping != nil {
		if _, err := fmt.Fprintf(out, "Tests: %q\n", mapping.Tests); err != nil {
			return err
		}
		if mapping.File != "" {
			if _, err := fmt.Fprintf(out, "Changed: %s\n", mapping.File); err != nil {
				return err
			}
		}
	}
	if review := request.Review; review != nil {
		if _, err := fmt.Fprintf(out, "Result: %s\nObservations: %q\n", review.Result, review.Description); err != nil {
			return err
		}
		if review.EvidenceID != 0 {
			if _, err := fmt.Fprintf(out, "Manual review: %d by %s\n", review.EvidenceID, review.Author); err != nil {
				return err
			}
		}
	}
	if request.Isolated {
		if _, err := fmt.Fprintln(out, "Isolated: distinct Go cases run in separate launches"); err != nil {
			return err
		}
	}
	for _, check := range request.Excluded {
		if _, err := fmt.Fprintf(out, "Excluded: %s / %s: %s\n", check.Requirement, check.Criterion, check.Reason); err != nil {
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
			Checks   []previewCheck       `json:"checks,omitempty"`
			Diff     string               `json:"diff,omitempty"`
			Approval string               `json:"approval"`
		}{prepared.Request, previewChecks(prepared.Plans), proposedDiff(prepared), prepared.Approval()})
	}
	if err := printRequest(out, prepared.Request); err != nil {
		return err
	}
	if err := printSelectedChecks(out, prepared.Plans); err != nil {
		return err
	}
	if prepared.Request.Kind == project.RequestKindMapping {
		for _, test := range prepared.UnprofiledTests() {
			if _, err := fmt.Fprintf(out, "Note: no profile runs %q, so the criterion stays pending until you add one\n", test); err != nil {
				return err
			}
		}
		for _, issue := range prepared.SelectionIssues() {
			if _, err := fmt.Fprintf(out, "Note: this link would block verification: %s\n", issue); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprint(out, proposedDiff(prepared)); err != nil {
			return err
		}
	}
	if prepared.Request.Kind == project.RequestKindManual {
		if _, err := fmt.Fprintln(out, "Approve with --author and your name only if you checked these observations yourself."); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(out, "Approval:", prepared.Approval())
	return err
}

func proposedDiff(prepared project.RequestPlan) string {
	if prepared.Request.Kind != project.RequestKindMapping {
		return ""
	}
	return prepared.MappingDiff()
}

func approveRequest(ctx context.Context, root, id, approval, author, format string, out io.Writer) error {
	prepared, err := project.PrepareRequest(ctx, root, id)
	if err != nil {
		return err
	}
	if prepared.Request.Kind != project.RequestKindVerification {
		return approveProposal(ctx, prepared, approval, author, format, out)
	}
	if author != "" {
		return errors.New("--author only applies to manual reviews")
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

func approveProposal(ctx context.Context, prepared project.RequestPlan, approval, author, format string, out io.Writer) error {
	var request project.AgentRequest
	var err error
	if prepared.Request.Kind == project.RequestKindManual {
		request, err = prepared.ConfirmReview(ctx, approval, author)
	} else if author != "" {
		return errors.New("--author only applies to manual reviews")
	} else {
		request, err = prepared.ApplyMapping(ctx, approval)
	}
	if err != nil {
		return err
	}
	if format == "json" {
		return json.NewEncoder(out).Encode(request)
	}
	if err := printRequest(out, request); err != nil {
		return err
	}
	if request.Mapping != nil {
		_, err = fmt.Fprintln(out, "Review and commit the mapping file, then verify the criterion.")
	}
	return err
}
