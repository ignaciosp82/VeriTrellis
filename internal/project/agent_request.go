package project

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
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
	Checks []RequestedCheck `json:"checks,omitempty"`
	// Excluded lists what the selection covers but has no check to run.
	Excluded []UnselectedCheck `json:"excluded,omitempty"`
	// Isolated asks to run distinct cases in separate launches.
	Isolated bool `json:"isolated,omitempty"`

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
	// Group lists the cases that share the launch of this check.
	Group []string `json:"group,omitempty"`
	// Operation fingerprints the check without workspace paths or environment,
	// so the approved run can prove that it is the requested one.
	Operation   string `json:"operation"`
	Result      string `json:"result,omitempty"`
	FailureKind string `json:"failure_kind,omitempty"`
	EvidenceID  int64  `json:"evidence_id,omitempty"`
}

// VerificationRequest selects the checks of one requirement, optionally
// narrowed to a criterion and to a profile or reusable group.
type VerificationRequest struct {
	Requirement, Criterion, Profile, Reason, Client string
	Isolated                                        bool
}

// UnselectedCheck is a mapped or missing check that a selection cannot run.
type UnselectedCheck struct {
	BatchCheck
	// Candidates are the reusable groups that match an ambiguous selector.
	Candidates []string `json:"candidates,omitempty"`
}

// VerificationPreview is what a request with the same selection would record.
// It carries no approval: only vt requests shows one, to a person.
type VerificationPreview struct {
	Revision string            `json:"revision"`
	Checks   []RequestedCheck  `json:"checks"`
	Excluded []UnselectedCheck `json:"excluded"`
	// Blocked lists what must be resolved before the selection can be requested.
	Blocked []UnselectedCheck `json:"blocked"`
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
	snapshot, preview, err := previewVerification(ctx, root, in)
	if err != nil {
		return AgentRequest{}, err
	}
	if len(preview.Blocked) != 0 {
		return AgentRequest{}, blockedSelection(preview.Blocked)
	}
	if len(preview.Checks) == 0 {
		return AgentRequest{}, errors.New("the selection has no automated criterion with a mapped test and a configured profile")
	}
	request := AgentRequest{Kind: RequestKindVerification, State: RequestPending, Revision: snapshot.revision, Requirement: in.Requirement,
		Criterion: in.Criterion, Profile: in.Profile, Reason: in.Reason, Client: clip(in.Client),
		RequestPayload: RequestPayload{Checks: preview.Checks, Excluded: preview.Excluded, Isolated: in.Isolated}}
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

// PreviewVerification resolves a selection as RequestVerification would and
// explains what it leaves out or blocks. It records and runs nothing.
func PreviewVerification(ctx context.Context, root string, in VerificationRequest) (VerificationPreview, error) {
	_, preview, err := previewVerification(ctx, root, in)
	return preview, err
}

func previewVerification(ctx context.Context, root string, in VerificationRequest) (*verificationSnapshot, VerificationPreview, error) {
	snapshot, err := loadVerificationSnapshot(ctx, root)
	if err != nil {
		return nil, VerificationPreview{}, err
	}
	if !snapshot.cfg.MCP.AllowVerificationRequests {
		return nil, VerificationPreview{}, errors.New("BLOCKED: the project does not set mcp.allow_verification_requests = true")
	}
	preview, err := snapshot.preview(in)
	return snapshot, preview, err
}

func blockedSelection(blocked []UnselectedCheck) error {
	first := blocked[0]
	more := ""
	if len(blocked) > 1 {
		more = fmt.Sprintf(" (and %d more, see preview_verification)", len(blocked)-1)
	}
	return fmt.Errorf("BLOCKED: %s / %s: %s%s", first.Requirement, first.Criterion, strings.TrimPrefix(first.Reason, "BLOCKED: "), more)
}

// preview lists the checks of a selection as the project declares them, without
// resolving executables or Docker images. It selects the profiles that vt
// verify would.
func (snapshot *verificationSnapshot) preview(in VerificationRequest) (VerificationPreview, error) {
	cfg := snapshot.cfg
	preview := VerificationPreview{Revision: snapshot.revision, Checks: []RequestedCheck{}, Excluded: []UnselectedCheck{}, Blocked: []UnselectedCheck{}}
	index, ok := snapshot.byID[in.Requirement]
	if !ok {
		return preview, fmt.Errorf("unknown requirement %q", in.Requirement)
	}
	scope, reusable := cfg.automatic[in.Profile]
	if _, ok := cfg.Profiles[in.Profile]; !ok && !reusable && in.Profile != "" {
		return preview, fmt.Errorf("unknown verification profile %q", in.Profile)
	}
	details := snapshot.details[index]
	if in.Criterion != "" && !slices.ContainsFunc(details.Criteria, func(c CriterionDetails) bool { return c.ID == in.Criterion }) {
		return preview, fmt.Errorf("unknown criterion %q for requirement %q", in.Criterion, in.Requirement)
	}
	profiles := cfg.profilesBySelector()
	var plans []VerificationPlan
	for _, criterion := range details.Criteria {
		if in.Criterion != "" && criterion.ID != in.Criterion {
			continue
		}
		unselected := UnselectedCheck{BatchCheck: BatchCheck{Requirement: details.ID, Criterion: criterion.ID}}
		if len(criterion.ManualSources) != 0 || len(criterion.Tests) == 0 {
			unselected.Reason = "no mapped tests"
			if len(criterion.ManualSources) != 0 {
				unselected.Reason = "manual review"
			}
			preview.Excluded = append(preview.Excluded, unselected)
			continue
		}
		selectors := map[string]bool{}
		for _, link := range criterion.Tests {
			selectors[link.Selector] = true
		}
		for _, selector := range slices.Sorted(maps.Keys(selectors)) {
			item := unselected
			item.Selector = selector
			names := profiles[selector]
			issue := cfg.selectionIssues[selector]
			switch {
			case issue != "" && (in.Profile == "" || reusable && len(names) == 0 && strings.HasPrefix(selector, scope.MatchPrefix)):
				item.Reason = issue
				if len(names) > 1 {
					item.Candidates, _, _ = cfg.matchScopes(selector)
				}
				preview.Blocked = append(preview.Blocked, item)
				continue
			case len(names) == 0 && in.Profile == "":
				item.Reason = cfg.unsupported(selector)
				preview.Excluded = append(preview.Excluded, item)
				continue
			}
			if reusable && strings.HasPrefix(selector, scope.MatchPrefix) && !slices.Contains(names, in.Profile+":"+selector) {
				item.Reason = fmt.Sprintf("%s runs this test instead of group %q", strings.Join(names, ", "), in.Profile)
				preview.Excluded = append(preview.Excluded, item)
				continue
			}
			for _, name := range names {
				if in.Profile != "" && name != in.Profile && !(reusable && name == in.Profile+":"+selector) {
					continue
				}
				check, plan, err := snapshot.requestedCheck(details, criterion, name)
				if err != nil {
					item.Profile, item.Reason = name, err.Error()
					preview.Blocked = append(preview.Blocked, item)
					continue
				}
				preview.Checks, plans = append(preview.Checks, check), append(plans, plan)
			}
		}
	}
	if len(preview.Checks) > maxRequestChecks {
		return preview, fmt.Errorf("the selection has %d checks; request at most %d", len(preview.Checks), maxRequestChecks)
	}
	if !in.Isolated {
		GroupChecks(plans)
		for i, plan := range plans {
			preview.Checks[i].Group = plan.GroupSelectors()
		}
	}
	return preview, nil
}

func (snapshot *verificationSnapshot) requestedCheck(details RequirementDetails, criterion CriterionDetails, name string) (RequestedCheck, VerificationPlan, error) {
	if !matchesSource(snapshot.sources, details, criterion) {
		return RequestedCheck{}, VerificationPlan{}, fmt.Errorf("criterion %q differs from its source; apply the requirements import again", criterion.ID)
	}
	declared, err := validateProfile(snapshot.cfg, name)
	if err != nil {
		return RequestedCheck{}, VerificationPlan{}, err
	}
	plan, err := buildVerificationPlan(snapshot.root, snapshot.revision, snapshot.cfg.Storage.Database, details, criterion, name, baseProfile(snapshot.cfg, declared), nil)
	if err != nil {
		return RequestedCheck{}, VerificationPlan{}, err
	}
	operation, _ := plan.contextHashes(snapshot.cfg.Profiles[name])
	// The preview groups checks as the review will, so complete what only the
	// resolution of a profile adds to its command.
	if declared.ResultFormat == "pytest" {
		plan.Command = append(slices.Clone(declared.Command), "-B", "-c", pytestBridge, declared.Selector)
	}
	if declared.Image != "" {
		// Only grouping reads this plan: checks with different images never share a launch.
		plan.Docker = &DockerPlan{Image: declared.Image}
	}
	return RequestedCheck{Requirement: details.ID, Criterion: criterion.ID, Profile: name, Selector: declared.Selector,
		Command: declared.Command, ResultFormat: declared.ResultFormat, TimeoutSeconds: declared.TimeoutSeconds, Operation: operation}, plan, nil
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

// ReadMCPRequest limits reads to tools granted both at startup and now.
// Filter before decoding a payload or looking up its revision. CLI-only
// suggestions never belong to an MCP permission.
func ReadMCPRequest(ctx context.Context, root, id string, session RequestPermissions) (AgentRequest, error) {
	root, cfg, err := verificationConfiguration(root)
	unavailable := errors.New("unknown or unavailable request")
	if err != nil {
		return AgentRequest{}, unavailable
	}
	rows, err := loadConfiguredRequests(ctx, root, cfg, `WHERE request_uid = ? AND
 ((kind = ? AND ?) OR (kind = ? AND ?) OR (kind = ? AND ?))`, id,
		RequestKindVerification, session.Verification && cfg.MCP.AllowVerificationRequests,
		RequestKindMapping, session.MappingProposals && cfg.MCP.AllowMappingProposals,
		RequestKindManual, session.ManualEvidenceProposals && cfg.MCP.AllowManualEvidenceProposals)
	if err != nil || len(rows) != 1 {
		return AgentRequest{}, unavailable
	}
	return rows[0], nil
}

func loadRequests(ctx context.Context, root, filter string, args ...any) ([]AgentRequest, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return nil, err
	}
	return loadConfiguredRequests(ctx, root, cfg, filter, args...)
}

func loadConfiguredRequests(ctx context.Context, root string, cfg configuration, filter string, args ...any) ([]AgentRequest, error) {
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
	cmd.Dir, cmd.Env = root, gitReadEnvironment(ctx, root)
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
// resolved plan and its group, which cover the project, revision, profile, command,
// executable and environment, the exact change of a mapping file, or the review
// and the criterion that it judges.
func (plan RequestPlan) Approval() string {
	digests := make([]string, 0, len(plan.Plans))
	for _, item := range plan.Plans {
		digests = append(digests, item.batchDigest())
	}
	return fingerprint(struct {
		Mode, Root, Database string
		Request              AgentRequest
		Digests              []string
		MappingFile          string `json:",omitempty"`
		Before, After        []byte `json:",omitempty"`
		Review               string `json:",omitempty"`
	}{"request", plan.root, plan.cfg.Storage.Database, plan.Request, digests, plan.edit.path, plan.edit.before, plan.edit.after, plan.review})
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
		if request.Mapping == nil {
			return RequestPlan{}, errors.New("missing mapping proposal")
		}
		return prepareMapping(ctx, root, request)
	case RequestKindManual:
		if request.Review == nil {
			return RequestPlan{}, errors.New("missing manual proposal")
		}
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
	if !request.Isolated {
		GroupChecks(prepared.Plans)
	}
	return prepared, nil
}

// Execute runs an approved verification request once and records its outcome. The request
// is claimed before the first command starts, so a second approval is denied
// even when it arrives at the same time or the run is interrupted.
func (plan RequestPlan) Execute(ctx context.Context, approval string, report func(VerificationPlan, VerificationResult) error) (AgentRequest, *SharedRuns, error) {
	if plan.Request.Kind != RequestKindVerification {
		return plan.Request, nil, errors.New("BLOCKED: expected a verification request")
	}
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
	head, err := headRevision(ctx, plan.root)
	if err != nil {
		return request, err
	}
	if head != request.Revision {
		return request, fmt.Errorf("BLOCKED: request %s is stale: it was made for commit %s", request.ID, request.Revision)
	}
	return plan.claimAndRun(ctx, action)
}

func (plan RequestPlan) claimAndRun(ctx context.Context, action func(*AgentRequest) error) (AgentRequest, error) {
	request := plan.Request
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
	// One launch records every check of its group, so keep their outcomes even
	// if the request stops before it reports them.
	defer func() {
		for i, item := range plan.Plans {
			if result, ok := shared.results[item.Approval]; ok {
				check := &request.Checks[i]
				check.Result, check.FailureKind, check.EvidenceID, check.Group = result.Outcome, result.FailureKind, result.ID, item.GroupSelectors()
			}
		}
	}()
	for _, item := range plan.Plans {
		result, err := shared.Execute(ctx, item, item.Approval)
		if err != nil {
			return shared, fmt.Errorf("%s / %s [%s]: %w", item.Requirement, item.Criterion, item.Profile, err)
		}
		if err := report(item, result); err != nil {
			return shared, err
		}
	}
	return shared, nil
}

func (plan RequestPlan) decide(ctx context.Context, from, to, note string, payload RequestPayload) error {
	return decideRequest(ctx, plan.root, plan.cfg, plan.Request, from, to, note, payload)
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
	return decideRequest(ctx, root, cfg, request, RequestPending, RequestRejected, "", request.RequestPayload)
}

func decideRequest(ctx context.Context, root string, cfg configuration, reviewed AgentRequest, from, to, note string, payload RequestPayload) error {
	id := reviewed.ID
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
		// Compare under the write lock. A stale plan cannot overwrite an
		// edited pending payload, even when its ID and commit are unchanged.
		if to == RequestStarted {
			rows, err := readRequests(ctx, conn, "WHERE request_uid = ? AND state = ?", id, RequestPending)
			if err != nil {
				return err
			}
			if len(rows) != 1 {
				return fmt.Errorf("BLOCKED: request %s was already decided", id)
			}
			if fingerprint(rows[0]) != fingerprint(reviewed) {
				return errors.New("BLOCKED: request changed after review")
			}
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
