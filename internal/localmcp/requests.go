package localmcp

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"veritrellis/internal/project"
)

type verificationRequestInput struct {
	Requirement string `json:"requirement" jsonschema:"Imported requirement ID to verify"`
	Criterion   string `json:"criterion,omitempty" jsonschema:"Only this criterion. Defaults to every automated criterion of the requirement"`
	Profile     string `json:"profile,omitempty" jsonschema:"Only this configured verification profile. Defaults to every profile of the mapped tests"`
	Reason      string `json:"reason" jsonschema:"Why the checks should run, for the person who decides. At most 500 bytes"`
}

type requestInput struct {
	ID string `json:"id" jsonschema:"Request ID"`
}

// addRequestTools registers the tools of a project that lets agents ask for
// verification runs. They only record and read requests: a person approves and
// runs them with vt requests.
func addRequestTools(server *mcp.Server, root string) {
	addRequest(server, "request_verification", "Request a verification run", "Ask a person to run the mapped checks of a requirement at the current commit. This runs nothing: it records a request that a person reviews and approves with vt requests --id <id>. Commit your changes first. Repeating a pending request returns the same one. Read the outcome with get_request.", false,
		func(ctx context.Context, client string, in verificationRequestInput) (project.AgentRequest, error) {
			return project.RequestVerification(ctx, root, project.VerificationRequest{
				Requirement: in.Requirement, Criterion: in.Criterion, Profile: in.Profile, Reason: in.Reason, Client: client})
		})
	addRequest(server, "get_request", "Read a request", "Read the state of a request made by an agent. PENDING waits for a person, STARTED is running, COMPLETED has a result and evidence ID for each check, INTERRUPTED stopped early, REJECTED was declined and STALE belongs to another commit. COMPLETED means that the checks ran, not that they passed.", true,
		func(ctx context.Context, _ string, in requestInput) (project.AgentRequest, error) {
			if strings.TrimSpace(in.ID) == "" || len(in.ID) > 64 {
				return project.AgentRequest{}, errors.New("id must be a request ID returned by a request tool")
			}
			return project.ReadAgentRequest(ctx, root, in.ID)
		})
}

// addRequest registers a tool that records or reads requests for a person's
// decision. None of them is destructive or reaches outside the project.
func addRequest[In, Out any](server *mcp.Server, name, title, description string, readOnly bool, handle func(context.Context, string, In) (Out, error)) {
	tool := &mcp.Tool{Name: name, Title: title, Description: description, Annotations: &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    readOnly,
		DestructiveHint: new(false),
		IdempotentHint:  true,
		OpenWorldHint:   new(false),
	}}
	mcp.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		client := ""
		if params := req.Session.InitializeParams(); params != nil && params.ClientInfo != nil {
			client = params.ClientInfo.Name
		}
		out, err := handle(ctx, client, in)
		return nil, out, err
	})
}
