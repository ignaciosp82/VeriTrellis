package project

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"
)

// States of a request made by an agent through MCP. A pending request turns
// stale by itself when the project moves to another revision.
const (
	RequestPending     = "PENDING"
	RequestStarted     = "STARTED"
	RequestCompleted   = "COMPLETED"
	RequestInterrupted = "INTERRUPTED"
	RequestRejected    = "REJECTED"
	RequestStale       = "STALE"
)

const (
	RequestKindVerification = "verification"
	RequestKindMapping      = "mapping"
	RequestKindManual       = "manual-evidence"
	RequestKindSuggestion   = "suggestion"

	maxPendingRequests = 50
	maxRequestReason   = 500
	maxRequestChecks   = 500
)

// AgentRequest is one request recorded for a person's decision, with its
// outcome. A request never runs or changes anything by itself.
type AgentRequest struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	State       string `json:"state"`
	Revision    string `json:"revision"`
	Requirement string `json:"requirement"`
	Criterion   string `json:"criterion,omitempty"`
	Profile     string `json:"profile,omitempty"`
	Reason      string `json:"reason"`
	// Client is the name that the MCP client reported. It is not verified.
	Client    string `json:"client,omitempty"`
	Requested string `json:"requested_at"`
	Decided   string `json:"decided_at,omitempty"`
	Note      string `json:"note,omitempty"`
	RequestPayload
}

// RequestPayload is what a request asks for. Its fields depend on the kind.
type RequestPayload struct {
	Checks  []RequestedCheck `json:"checks,omitempty"`
	Mapping *ProposedMapping `json:"mapping,omitempty"`
	Review  *ProposedReview  `json:"review,omitempty"`
	// Suggestion explains a test link that vt suggest ranked.
	Suggestion *SuggestedTest `json:"suggestion,omitempty"`
}

// RequestedCheck is one check of a verification request with the outcome of
// its approved run.
type RequestedCheck struct {
	Requirement    string   `json:"requirement"`
	Criterion      string   `json:"criterion"`
	Profile        string   `json:"profile"`
	Selector       string   `json:"selector"`
	Command        []string `json:"command"`
	ResultFormat   string   `json:"result_format"`
	TimeoutSeconds int      `json:"timeout_seconds"`
	// Operation fingerprints the check without workspace paths or environment,
	// so the approved run can prove that it is the requested one.
	Operation   string `json:"operation"`
	Result      string `json:"result,omitempty"`
	FailureKind string `json:"failure_kind,omitempty"`
	EvidenceID  int64  `json:"evidence_id,omitempty"`
}

// VerificationRequest selects the checks of one requirement, optionally
// narrowed to a criterion or a profile.
type VerificationRequest struct {
	Requirement, Criterion, Profile, Reason, Client string
}

// RequestPermissions are the kinds of request that a project accepts from
// MCP clients. Each one is a separate setting.
type RequestPermissions struct {
	Verification, MappingProposals, ManualEvidenceProposals bool
}

// AllowedRequests reads the current permissions of a project. A project that
// cannot be read allows nothing.
func AllowedRequests(root string) RequestPermissions {
	_, cfg, err := verificationConfiguration(root)
	if err != nil {
		return RequestPermissions{}
	}
	return RequestPermissions{cfg.MCP.AllowVerificationRequests, cfg.MCP.AllowMappingProposals, cfg.MCP.AllowManualEvidenceProposals}
}

// RequestVerification records a request to run checks. It resolves no
// executable, runs no check and returns the same request again while it is
// pending on the same revision.
func RequestVerification(ctx context.Context, root string, in VerificationRequest) (AgentRequest, error) {
	if err := checkRequest(in.Requirement, &in.Reason); err != nil {
		return AgentRequest{}, err
	}
	snapshot, err := loadVerificationSnapshot(ctx, root)
	if err != nil {
		return AgentRequest{}, err
	}
	if !snapshot.cfg.MCP.AllowVerificationRequests {
		return AgentRequest{}, errors.New("BLOCKED: the project does not set mcp.allow_verification_requests = true")
	}
	checks, err := snapshot.requestedChecks(in)
	if err != nil {
		return AgentRequest{}, err
	}
	request := AgentRequest{Kind: RequestKindVerification, State: RequestPending, Revision: snapshot.revision, Requirement: in.Requirement,
		Criterion: in.Criterion, Profile: in.Profile, Reason: in.Reason, Client: clip(in.Client), RequestPayload: RequestPayload{Checks: checks}}
	return request, recordRequest(ctx, snapshot.root, snapshot.cfg, &request)
}

func checkRequest(requirement string, reason *string) error {
	*reason = strings.TrimSpace(*reason)
	switch {
	case strings.TrimSpace(requirement) == "":
		return errors.New("a requirement is required")
	case *reason == "" || len(*reason) > maxRequestReason:
		return fmt.Errorf("a reason of at most %d bytes is required", maxRequestReason)
	}
	return nil
}

// requestedChecks lists the checks of a selection as the project declares
// them, without resolving executables or Docker images.
func (snapshot *verificationSnapshot) requestedChecks(in VerificationRequest) ([]RequestedCheck, error) {
	index, ok := snapshot.byID[in.Requirement]
	if !ok {
		return nil, fmt.Errorf("unknown requirement %q", in.Requirement)
	}
	if _, ok := snapshot.cfg.Profiles[in.Profile]; !ok && in.Profile != "" {
		return nil, fmt.Errorf("unknown verification profile %q", in.Profile)
	}
	details := snapshot.details[index]
	if in.Criterion != "" && !slices.ContainsFunc(details.Criteria, func(c CriterionDetails) bool { return c.ID == in.Criterion }) {
		return nil, fmt.Errorf("unknown criterion %q for requirement %q", in.Criterion, in.Requirement)
	}
	checks := []RequestedCheck{}
	for _, criterion := range details.Criteria {
		if in.Criterion != "" && criterion.ID != in.Criterion || len(criterion.ManualSources) != 0 {
			continue
		}
		if in.Profile == "" {
			for _, link := range criterion.Tests {
				if reason := snapshot.cfg.selectionIssues[link.Selector]; reason != "" {
					return nil, fmt.Errorf("BLOCKED: %s", reason)
				}
			}
		}
		for _, name := range snapshot.profileNames() {
			if in.Profile != "" && name != in.Profile || !slices.ContainsFunc(criterion.Tests, func(link TestLink) bool { return link.Selector == snapshot.cfg.Profiles[name].Selector }) {
				continue
			}
			if !matchesSource(snapshot.sources, details, criterion) {
				return nil, fmt.Errorf("criterion %q differs from its source; apply the requirements import again", criterion.ID)
			}
			check, err := snapshot.requestedCheck(details, criterion, name)
			if err != nil {
				return nil, fmt.Errorf("%s / %s [%s]: %w", details.ID, criterion.ID, name, err)
			}
			checks = append(checks, check)
		}
	}
	if len(checks) == 0 {
		return nil, errors.New("the selection has no automated criterion with a mapped test and a configured profile")
	}
	if len(checks) > maxRequestChecks {
		return nil, fmt.Errorf("the selection has %d checks; request at most %d", len(checks), maxRequestChecks)
	}
	return checks, nil
}

func (snapshot *verificationSnapshot) requestedCheck(details RequirementDetails, criterion CriterionDetails, name string) (RequestedCheck, error) {
	declared, err := validateProfile(snapshot.cfg, name)
	if err != nil {
		return RequestedCheck{}, err
	}
	plan, err := buildVerificationPlan(snapshot.root, snapshot.revision, snapshot.cfg.Storage.Database, details, criterion, name, baseProfile(snapshot.cfg, declared), nil)
	if err != nil {
		return RequestedCheck{}, err
	}
	operation, _ := plan.contextHashes(snapshot.cfg.Profiles[name])
	return RequestedCheck{Requirement: details.ID, Criterion: criterion.ID, Profile: name, Selector: declared.Selector,
		Command: declared.Command, ResultFormat: declared.ResultFormat, TimeoutSeconds: declared.TimeoutSeconds, Operation: operation}, nil
}

// recordRequest stores a pending request, or returns the identical one that is
// already pending on the revision.
func recordRequest(ctx context.Context, root string, cfg configuration, request *AgentRequest) error {
	payload, err := json.Marshal(request.RequestPayload)
	if err != nil {
		return err
	}
	var id [6]byte
	rand.Read(id[:])
	db, err := openDatabase(root, cfg.Storage.Database, false)
	if err != nil {
		return fmt.Errorf("open project database: %w", err)
	}
	defer db.Close()
	return databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		if err := migrate(ctx, conn, cfg.Project.Name); err != nil {
			return err
		}
		pending, err := readRequests(ctx, conn, "WHERE state = ? AND revision = ?", RequestPending, request.Revision)
		if err != nil {
			return err
		}
		for _, other := range pending {
			stored, err := json.Marshal(other.RequestPayload)
			if err != nil {
				return err
			}
			if other.Kind == request.Kind && other.Requirement == request.Requirement && other.Criterion == request.Criterion && string(stored) == string(payload) {
				*request = other
				return nil
			}
		}
		// The cap bounds what agents leave waiting, not decisions that a person
		// makes right now with vt suggest.
		if request.Kind != RequestKindSuggestion && len(pending) >= maxPendingRequests {
			return fmt.Errorf("%d requests are already pending; a person must decide them first with vt requests", len(pending))
		}
		request.ID = fmt.Sprintf("%x", id)
		return conn.QueryRowContext(ctx, `
			INSERT INTO agent_request (request_uid, kind, state, revision, requirement, criterion, profile, reason, client, payload_json)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING requested_at`,
			request.ID, request.Kind, request.State, request.Revision, request.Requirement, request.Criterion, request.Profile, request.Reason, request.Client, string(payload)).
			Scan(&request.Requested)
	})
}

func readRequests(ctx context.Context, conn *sql.Conn, filter string, args ...any) ([]AgentRequest, error) {
	rows, err := conn.QueryContext(ctx, `
		SELECT request_uid, kind, state, revision, requirement, criterion, profile, reason, client, requested_at, decided_at, note, payload_json
		FROM agent_request `+filter+` ORDER BY id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	requests := []AgentRequest{}
	for rows.Next() {
		var item AgentRequest
		var payload string
		if err := rows.Scan(&item.ID, &item.Kind, &item.State, &item.Revision, &item.Requirement, &item.Criterion, &item.Profile, &item.Reason,
			&item.Client, &item.Requested, &item.Decided, &item.Note, &payload); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(payload), &item.RequestPayload); err != nil {
			return nil, fmt.Errorf("request %s has an unreadable payload: %w", item.ID, err)
		}
		requests = append(requests, item)
	}
	return requests, rows.Err()
}

// ListAgentRequests reads the recorded requests, newest first. Without all it
// returns only those that still wait for a decision.
func ListAgentRequests(ctx context.Context, root string, all bool) ([]AgentRequest, error) {
	if all {
		return loadRequests(ctx, root, "")
	}
	requests, err := loadRequests(ctx, root, "WHERE state = ?", RequestPending)
	return slices.DeleteFunc(requests, func(item AgentRequest) bool { return item.State != RequestPending }), err
}

// ReadAgentRequest reads one request with the outcome of its approved run.
func ReadAgentRequest(ctx context.Context, root, id string) (AgentRequest, error) {
	requests, err := loadRequests(ctx, root, "WHERE request_uid = ?", id)
	if err != nil {
		return AgentRequest{}, err
	}
	if len(requests) == 0 {
		return AgentRequest{}, fmt.Errorf("unknown request %q", id)
	}
	return requests[0], nil
}

func loadRequests(ctx context.Context, root, filter string, args ...any) ([]AgentRequest, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return nil, err
	}
	db, err := openReadOnlyDatabase(root, cfg.Storage.Database)
	if err != nil {
		return nil, fmt.Errorf("open project database: %w", err)
	}
	defer db.Close()
	requests := []AgentRequest{}
	err = databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil || version < 12 {
			return err
		}
		requests, err = readRequests(ctx, conn, filter, args...)
		return err
	})
	if err != nil {
		return nil, err
	}
	head := ""
	for i := range requests {
		if requests[i].State != RequestPending {
			continue
		}
		if head == "" {
			if head, err = headRevision(ctx, root); err != nil {
				return nil, err
			}
		}
		if requests[i].Revision != head {
			requests[i].State = RequestStale
		}
	}
	return requests, nil
}

func headRevision(ctx context.Context, root string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--verify", "HEAD")
	cmd.Dir, cmd.Env = root, gitReadEnvironment()
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("resolve Git commit: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// RequestPlan is a pending request resolved in this workspace: the exact plans
// that an approval would run.
type RequestPlan struct {
	Request AgentRequest
	// Plans are the checks of a verification request.
	Plans  []VerificationPlan
	edit   mappingEdit
	review string
	root   string
	cfg    configuration
}

// Approval binds a decision to this request and to what it would do: every
// resolved plan, which covers the project, revision, profile, command,
// executable and environment, the exact change of a mapping file, or the review
// and the criterion that it judges.
func (plan RequestPlan) Approval() string {
	digests := make([]string, 0, len(plan.Plans))
	for _, item := range plan.Plans {
		digests = append(digests, item.Approval)
	}
	return fingerprint(struct {
		Mode, Request, Revision string
		Digests                 []string
		MappingFile             string `json:",omitempty"`
		Before, After           []byte `json:",omitempty"`
		Review                  string `json:",omitempty"`
	}{"request", plan.Request.ID, plan.Request.Revision, digests, plan.edit.path, plan.edit.before, plan.edit.after, plan.review})
}

// PrepareRequest resolves a pending request for review. It is denied when the
// request was already decided, the revision moved or a check is no longer the
// requested one.
func PrepareRequest(ctx context.Context, root, id string) (RequestPlan, error) {
	request, err := ReadAgentRequest(ctx, root, id)
	if err != nil {
		return RequestPlan{}, err
	}
	switch request.State {
	case RequestPending:
	case RequestStale:
		return RequestPlan{}, fmt.Errorf("BLOCKED: request %s is stale: it was made for commit %s", id, request.Revision)
	default:
		return RequestPlan{}, fmt.Errorf("BLOCKED: request %s was already decided (%s)", id, request.State)
	}
	switch request.Kind {
	case RequestKindVerification:
	case RequestKindMapping, RequestKindSuggestion:
		return prepareMapping(ctx, root, request)
	case RequestKindManual:
		return prepareReview(ctx, root, request)
	default:
		return RequestPlan{}, fmt.Errorf("unsupported request kind %q", request.Kind)
	}
	snapshot, err := loadVerificationSnapshot(ctx, root)
	if err != nil {
		return RequestPlan{}, err
	}
	if snapshot.revision != request.Revision {
		return RequestPlan{}, fmt.Errorf("BLOCKED: request %s is stale: it was made for commit %s", id, request.Revision)
	}
	prepared := RequestPlan{Request: request, root: snapshot.root, cfg: snapshot.cfg}
	for _, check := range request.Checks {
		plan, err := snapshot.plan(ctx, check.Requirement, check.Criterion, check.Profile)
		if err != nil {
			return RequestPlan{}, fmt.Errorf("%s / %s [%s]: %w", check.Requirement, check.Criterion, check.Profile, err)
		}
		if operation, _ := plan.contextHashes(snapshot.cfg.Profiles[check.Profile]); operation != check.Operation {
			return RequestPlan{}, fmt.Errorf("BLOCKED: %s / %s [%s] changed after the request; ask for a new one", check.Requirement, check.Criterion, check.Profile)
		}
		prepared.Plans = append(prepared.Plans, plan)
	}
	return prepared, nil
}

// Execute runs an approved verification request once and records its outcome. The request
// is claimed before the first command starts, so a second approval is denied
// even when it arrives at the same time or the run is interrupted.
func (plan RequestPlan) Execute(ctx context.Context, approval string, report func(VerificationPlan, VerificationResult) error) (AgentRequest, *SharedRuns, error) {
	var shared *SharedRuns
	request, err := plan.complete(ctx, approval, func(request *AgentRequest) (err error) {
		shared, err = plan.run(ctx, request, report)
		return err
	})
	return request, shared, err
}

// complete claims an approved request, performs its action once and records
// the outcome.
func (plan RequestPlan) complete(ctx context.Context, approval string, action func(*AgentRequest) error) (AgentRequest, error) {
	request := plan.Request
	if approval == "" || approval != plan.Approval() {
		return request, errors.New("BLOCKED: approval does not match the request; review it again with vt requests --id")
	}
	if err := plan.decide(ctx, RequestPending, RequestStarted, "", request.RequestPayload); err != nil {
		return request, err
	}
	request.State = RequestCompleted
	failure := action(&request)
	if failure != nil {
		request.State, request.Note = RequestInterrupted, clip(failure.Error())
	}
	save := func(ctx context.Context) error {
		return plan.decide(ctx, RequestStarted, request.State, request.Note, request.RequestPayload)
	}
	// Wait for another verification that holds the database, so that the outcome is not lost.
	err := save(ctx)
	for errors.Is(err, errDatabaseBusy) && ctx.Err() == nil {
		err = save(ctx)
	}
	if err != nil && ctx.Err() != nil {
		// Keep what was done even if the caller was canceled.
		saving, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		err = save(saving)
	}
	return request, errors.Join(failure, err)
}

func (plan RequestPlan) run(ctx context.Context, request *AgentRequest, report func(VerificationPlan, VerificationResult) error) (*SharedRuns, error) {
	shared := NewSharedRuns(plan.Plans)
	request.Checks = slices.Clone(request.Checks)
	for i, item := range plan.Plans {
		result, err := shared.Execute(ctx, item, item.Approval)
		if err != nil {
			return shared, fmt.Errorf("%s / %s [%s]: %w", item.Requirement, item.Criterion, item.Profile, err)
		}
		check := &request.Checks[i]
		check.Result, check.FailureKind, check.EvidenceID = result.Outcome, result.FailureKind, result.ID
		if err := report(item, result); err != nil {
			return shared, err
		}
	}
	return shared, nil
}

func (plan RequestPlan) decide(ctx context.Context, from, to, note string, payload RequestPayload) error {
	return decideRequest(ctx, plan.root, plan.cfg, plan.Request.ID, from, to, note, payload)
}

// RejectRequest records that a person declined a pending or stale request.
func RejectRequest(ctx context.Context, root, id string) error {
	request, err := ReadAgentRequest(ctx, root, id)
	if err != nil {
		return err
	}
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return err
	}
	return decideRequest(ctx, root, cfg, id, RequestPending, RequestRejected, "", request.RequestPayload)
}

func decideRequest(ctx context.Context, root string, cfg configuration, id, from, to, note string, payload RequestPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	db, err := openDatabase(root, cfg.Storage.Database, false)
	if err != nil {
		return fmt.Errorf("open project database: %w", err)
	}
	defer db.Close()
	return databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		if err := migrate(ctx, conn, cfg.Project.Name); err != nil {
			return err
		}
		result, err := conn.ExecContext(ctx, `
			UPDATE agent_request SET state = ?, note = ?, payload_json = ?, decided_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
			WHERE request_uid = ? AND state = ?`, to, note, string(data), id, from)
		if err != nil {
			return err
		}
		if changed, err := result.RowsAffected(); err != nil || changed != 1 {
			return errors.Join(fmt.Errorf("BLOCKED: request %s was already decided", id), err)
		}
		return nil
	})
}
