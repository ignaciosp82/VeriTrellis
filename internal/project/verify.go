package project

import (
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"veritrellis/internal/requirements"
)

type verificationProfile struct {
	groupable      bool
	EvidenceType   string   `toml:"evidence_type,omitempty"`
	EvidenceOrigin string   `toml:"evidence_origin,omitempty"`
	Selector       string   `toml:"selector"`
	Command        []string `toml:"command"`
	TimeoutSeconds int      `toml:"timeout_seconds"`
	ResultFormat   string   `toml:"result_format"`
	Image          string   `toml:"image"`
}

type VerificationPlan struct {
	EvidenceType                                              string `json:"evidence_type,omitempty"`
	EvidenceOrigin                                            string `json:"evidence_origin,omitempty"`
	Root, Revision, Requirement, Criterion, Profile, Selector string
	MappingSources                                            []string
	CriterionContent                                          string
	Command                                                   []string
	ExecutableHash, EnvironmentHash, Platform                 string
	ResultFormat                                              string
	// MinimumSeverity is the dependency scan threshold of an osv-scanner profile.
	MinimumSeverity string `json:"minimum_severity,omitempty"`
	// MinimumScore is the mutation score threshold of a mutation-json profile.
	MinimumScore   int `json:"minimum_score,omitempty"`
	TimeoutSeconds int
	Approval       string
	Docker         *DockerPlan `json:"docker,omitempty"`

	criterionID int64
	database    string
	environment []string
	groupable   bool
	group       *checkGroup
}

type VerificationResult struct {
	ID      int64
	Outcome string
	// FailureKind is the JUnit element behind a FAILED case: failure or error.
	FailureKind string
	ExitCode    *int
	Duration    time.Duration
	// Scan is the normalized dependency scan of a native scanner profile.
	Scan *ScanSummary
	// Mutation is the normalized report of a mutation-json profile.
	Mutation *MutationSummary
	cases    map[string]caseResult
}

type resolvedProfile struct {
	verificationProfile
	command         []string
	binaryHash      string
	docker          *DockerPlan
	minimumSeverity string
	minimumScore    int
}

func PrepareVerification(ctx context.Context, root, requirementID, criterionID, profileName string) (VerificationPlan, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return VerificationPlan{}, err
	}
	// Explicit profiles must still fail closed on unavailable isolation
	// before inspecting Git or the project database.
	var profile resolvedProfile
	_, automatic := cfg.automatic[profileName]
	infer := profileName == "" || automatic
	if !infer {
		profile, err = resolveProfile(ctx, cfg, profileName)
		if err != nil {
			return VerificationPlan{}, err
		}
	}
	revision, err := cleanRevision(ctx, root, cfg.Storage.Database)
	if err != nil {
		return VerificationPlan{}, err
	}
	details, err := InspectRequirement(ctx, root, requirementID)
	if err != nil {
		return VerificationPlan{}, err
	}
	index := slices.IndexFunc(details.Criteria, func(item CriterionDetails) bool { return item.ID == criterionID })
	if index < 0 {
		return VerificationPlan{}, fmt.Errorf("unknown criterion %q for requirement %q", criterionID, requirementID)
	}
	criterion := details.Criteria[index]
	if infer {
		profileName, err = cfg.selectProfile(criterion, profileName)
		if err != nil {
			return VerificationPlan{}, err
		}
		profile, err = resolveProfile(ctx, cfg, profileName)
		if err != nil {
			return VerificationPlan{}, err
		}
	}
	items, err := scanRequirements(root, cfg.Paths.Specifications, cfg.Paths.Importer)
	if err != nil {
		return VerificationPlan{}, err
	}
	if !matchesSource(items, details, criterion) {
		return VerificationPlan{}, errors.New("the imported criterion differs from its source; apply the requirements import again")
	}
	return buildVerificationPlan(root, revision, cfg.Storage.Database, details, criterion, profileName, profile, verificationEnvironment())
}

func verificationConfiguration(root string) (string, configuration, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", configuration{}, err
	}
	root, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return "", configuration{}, err
	}
	cfg, exists, err := loadConfiguration(filepath.Join(root, ConfigFile), filepath.Base(root))
	if err != nil {
		return "", configuration{}, err
	}
	if !exists {
		return "", configuration{}, errors.New("initialize the project with vt init first")
	}
	if len(cfg.automatic) > 0 {
		if err := cfg.resolveMappedProfiles(root); err != nil {
			return "", configuration{}, err
		}
	}
	cfg.contexts = &executionContexts{binaries: make(map[string]string), docker: make(map[string]DockerPlan)}
	return root, cfg, nil
}

// executionContexts holds what the profiles of one loaded configuration share:
// the digest of each executable and the Docker engine of each image. A plan is
// prepared again from a new configuration before its command starts, so a change
// after approval is still detected.
type executionContexts struct {
	binaries map[string]string
	docker   map[string]DockerPlan
}

func (contexts *executionContexts) digest(path string) (string, error) {
	if contexts == nil {
		return fileDigest(path)
	}
	digest, ok := contexts.binaries[path]
	if !ok {
		var err error
		if digest, err = fileDigest(path); err != nil {
			return "", err
		}
		contexts.binaries[path] = digest
	}
	return digest, nil
}

func (contexts *executionContexts) engine(ctx context.Context, image string) (*DockerPlan, error) {
	if contexts == nil {
		return resolveDocker(ctx, image)
	}
	plan, ok := contexts.docker[image]
	if !ok {
		resolved, err := resolveDocker(ctx, image)
		if err != nil {
			return nil, err
		}
		plan = *resolved
		contexts.docker[image] = plan
	}
	plan.Flags = slices.Clone(plan.Flags)
	return &plan, nil
}

func fileDigest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func baseProfile(cfg configuration, profile verificationProfile) resolvedProfile {
	resolved := resolvedProfile{verificationProfile: profile, command: slices.Clone(profile.Command)}
	if profile.ResultFormat == "osv-scanner" {
		resolved.minimumSeverity = cmp.Or(cfg.Security.MinimumSeverity, defaultMinimumSeverity)
	}
	if profile.ResultFormat == mutationFormat && cfg.Mutation.MinimumScore != nil {
		resolved.minimumScore = *cfg.Mutation.MinimumScore
	}
	return resolved
}

// validateProfile checks the execution policy and the declaration of a profile
// without resolving its executable or image.
func validateProfile(cfg configuration, name string) (verificationProfile, error) {
	profile, ok := cfg.Profiles[name]
	if !ok {
		return verificationProfile{}, fmt.Errorf("unknown verification profile %q", name)
	}
	return validateDeclaration(cfg, profile)
}

// validateExecution requires an explicit execution mode before any check runs.
func (cfg configuration) validateExecution() error {
	mode := cfg.Security.ExecutionMode
	if mode == "docker" && cfg.Security.AllowNetwork {
		return errors.New("BLOCKED: Docker execution requires allow_network = false")
	}
	if mode != "docker" && (mode != "local" || !cfg.Security.AllowNetwork) {
		return errors.New("BLOCKED: configure offline Docker execution or explicit trusted local mode")
	}
	return nil
}

func validateDeclaration(cfg configuration, profile verificationProfile) (verificationProfile, error) {
	if err := cfg.validateExecution(); err != nil {
		return verificationProfile{}, err
	}
	if len(profile.Command) == 0 || profile.Command[0] == "" || profile.TimeoutSeconds < 1 || profile.TimeoutSeconds > 86400 {
		return verificationProfile{}, errors.New("profile requires a command and a timeout between 1 and 86400 seconds")
	}
	switch profile.ResultFormat {
	case "", "exit-code":
		profile.ResultFormat = "exit-code"
	case "go-test-json":
		pkg, test, ok := strings.Cut(profile.Selector, "::")
		if !ok || pkg == "" || test == "" {
			return verificationProfile{}, errors.New("Go test selectors must use package::TestName")
		}
	case "pytest":
		if err := validatePytestProfile(profile); err != nil {
			return verificationProfile{}, err
		}
	case "junit-xml":
		if err := validateJUnitProfile(profile); err != nil {
			return verificationProfile{}, err
		}
	case "govulncheck":
		if !validModule(profile.Selector) {
			return verificationProfile{}, errors.New("govulncheck selector must be the Go module path declared in go.mod")
		}
	case "osv-scanner":
		if err := validateOSVProfile(profile); err != nil {
			return verificationProfile{}, err
		}
	case mutationFormat:
		if err := validateMutationProfile(profile); err != nil {
			return verificationProfile{}, err
		}
		if cfg.Mutation.MinimumScore == nil {
			return verificationProfile{}, errors.New("BLOCKED: set mutation.minimum_score from 1 to 100 to judge mutation reports")
		}
	default:
		return verificationProfile{}, fmt.Errorf("unsupported result format %q", profile.ResultFormat)
	}
	if err := profile.validateEvidence(); err != nil {
		return verificationProfile{}, err
	}
	return profile, nil
}

func resolveProfile(ctx context.Context, cfg configuration, name string) (resolvedProfile, error) {
	profile, err := validateProfile(cfg, name)
	if err != nil {
		return resolvedProfile{}, err
	}
	mode := cfg.Security.ExecutionMode
	resolved := baseProfile(cfg, profile)
	if mode == "docker" {
		docker, err := cfg.contexts.engine(ctx, profile.Image)
		if err != nil {
			return resolvedProfile{}, err
		}
		if kind, ok := reportKinds[profile.ResultFormat]; ok {
			docker.Bootstrap = kind.dockerBootstrap()
			docker.Flags = append(docker.Flags, "--env="+kind.variable+"="+kind.dockerDir)
		}
		resolved.docker = docker
	} else {
		if profile.Image != "" {
			return resolvedProfile{}, errors.New("BLOCKED: a Docker image requires Docker execution mode")
		}
		command, binaryHash, err := resolveCommand(profile.Command, profile.ResultFormat == "pytest", cfg.contexts)
		if err != nil {
			return resolvedProfile{}, err
		}
		resolved.command, resolved.binaryHash = command, binaryHash
	}
	if profile.ResultFormat == "pytest" {
		resolved.command = append(resolved.command, "-B", "-c", pytestBridge, profile.Selector)
	}
	return resolved, nil
}

func buildVerificationPlan(root, revision, database string, details RequirementDetails, criterion CriterionDetails, profileName string, profile resolvedProfile, env []string) (VerificationPlan, error) {
	var mappings []string
	for _, mapping := range criterion.Tests {
		if mapping.Selector == profile.Selector {
			mappings = append(mappings, mapping.Source)
		}
	}
	if len(mappings) == 0 {
		return VerificationPlan{}, fmt.Errorf("profile %q is not mapped to criterion %q", profileName, criterion.ID)
	}
	plan := VerificationPlan{
		EvidenceType: profile.EvidenceType, EvidenceOrigin: profile.EvidenceOrigin,
		Root: root, Revision: revision, Requirement: details.ID, Criterion: criterion.ID,
		Profile: profileName, Selector: profile.Selector, Command: profile.command, TimeoutSeconds: profile.TimeoutSeconds, ResultFormat: profile.ResultFormat,
		MinimumSeverity: profile.minimumSeverity, MinimumScore: profile.minimumScore,
		MappingSources: mappings, CriterionContent: criterion.Title + "\n" + criterion.Body,
		ExecutableHash: profile.binaryHash, EnvironmentHash: fingerprint(env), Platform: runtime.GOOS + "/" + runtime.GOARCH,
		Docker:      profile.docker,
		criterionID: criterion.rowID, database: database, environment: env, groupable: profile.groupable,
	}
	plan.Approval = fingerprint(struct {
		Plan        VerificationPlan
		Database    string
		CriterionID int64
	}{plan, plan.database, plan.criterionID})
	return plan, nil
}

func matchesSource(items []requirements.Requirement, details RequirementDetails, criterion CriterionDetails) bool {
	for _, item := range items {
		if item.Source != details.Source || item.Line != details.Line || item.Title != details.Title || item.Body != details.Body {
			continue
		}
		if externalOrLocalID(item.ExternalID, details.rowID) != details.ID {
			continue
		}
		for _, current := range item.Criteria {
			if current.Line == criterion.Line && current.Title == criterion.Title && current.Body == criterion.Body &&
				externalOrLocalID(current.ExternalID, criterion.rowID) == criterion.ID {
				return true
			}
		}
	}
	return false
}

func resolveCommand(args []string, preserveInvocation bool, contexts *executionContexts) ([]string, string, error) {
	if !filepath.IsAbs(args[0]) && strings.ContainsAny(args[0], `/\`) {
		return nil, "", errors.New("use a command on PATH or an absolute executable path")
	}
	invocation, err := exec.LookPath(args[0])
	if err != nil {
		return nil, "", err
	}
	path, err := filepath.EvalSymlinks(invocation)
	if err != nil {
		return nil, "", err
	}
	if !filepath.IsAbs(path) {
		return nil, "", errors.New("command did not resolve to an absolute executable path")
	}
	if runtime.GOOS == "windows" && !strings.EqualFold(filepath.Ext(path), ".exe") {
		return nil, "", errors.New("local verification requires a native .exe on Windows")
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, "", err
	}
	if !info.Mode().IsRegular() {
		return nil, "", errors.New("verification command must be a regular executable file")
	}
	digest, err := contexts.digest(path)
	if err != nil {
		return nil, "", err
	}
	if preserveInvocation {
		path = invocation
	}
	return append([]string{path}, args[1:]...), digest, nil
}

func (plan VerificationPlan) DisplayCommand() []string {
	command := plan.Command
	if plan.ResultFormat == "pytest" {
		command = slices.Clone(command)
		command[3] = "<vt pytest adapter>"
	}
	if plan.Docker != nil {
		return append([]string{plan.Docker.Executable, "--host", plan.Docker.Host}, plan.Docker.runArgs("<temporary-name>", command)...)
	}
	return command
}

func verificationEnvironment() []string {
	env := make([]string, 0, 12)
	for _, key := range []string{"PATH", "SystemRoot", "WINDIR", "TMP", "TEMP", "TMPDIR", "HOME", "USERPROFILE", "LOCALAPPDATA", "GOCACHE", "GOMODCACHE"} {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}
	return append(env, "GOENV=off", "GOTOOLCHAIN=local", "CGO_ENABLED=0")
}

func fingerprint(data any) string {
	encoded, err := json.Marshal(data)
	if err != nil {
		panic(err) // Callers only use JSON-compatible values.
	}
	return fmt.Sprintf("%x", sha256.Sum256(encoded))
}

func ExecuteVerification(ctx context.Context, plan VerificationPlan, approval string) (VerificationResult, error) {
	return executeVerification(ctx, plan, approval, nil)
}

// SharedRuns lets an approved batch run each distinct check command once.
// Identical checks reuse their outcome. Opted-in groups select
// the outcome of each case independently for every mapped criterion. The plans
// sharing a run are checked against one project snapshot before the command
// starts and recorded together in the transaction that ran it.
type SharedRuns struct {
	plans   []VerificationPlan
	results map[string]VerificationResult
	runs    int
	history *historyCapture
}

// NewSharedRuns prepares the shared runs of an approved batch of plans.
func NewSharedRuns(plans []VerificationPlan) *SharedRuns {
	return &SharedRuns{plans: plans, results: make(map[string]VerificationResult)}
}

// Execute verifies one plan of a batch, reusing an earlier identical run.
func (shared *SharedRuns) Execute(ctx context.Context, plan VerificationPlan, approval string) (VerificationResult, error) {
	return executeVerification(ctx, plan, approval, shared)
}

// Runs reports how many check commands were actually started.
func (shared *SharedRuns) Runs() int {
	return shared.runs
}

func (plan VerificationPlan) runKey() string {
	if plan.group != nil {
		return plan.group.key
	}
	return fingerprint(struct {
		Root, Revision, Profile, Selector, ExecutableHash, EnvironmentHash, Platform, ResultFormat string
		Command, Environment                                                                       []string
		TimeoutSeconds                                                                             int
		Docker                                                                                     *DockerPlan
		MinimumSeverity                                                                            string `json:",omitempty"`
		MinimumScore                                                                               int    `json:",omitempty"`
	}{plan.Root, plan.Revision, plan.Profile, plan.Selector, plan.ExecutableHash, plan.EnvironmentHash, plan.Platform, plan.ResultFormat,
		plan.Command, plan.environment, plan.TimeoutSeconds, plan.Docker, plan.MinimumSeverity, plan.MinimumScore})
}

// group returns the plan followed by the batch plans not yet recorded that
// share its run.
func (shared *SharedRuns) group(plan VerificationPlan) []VerificationPlan {
	group := []VerificationPlan{plan}
	if shared == nil {
		return group
	}
	key := plan.runKey()
	seen := map[string]bool{plan.Approval: true}
	for _, other := range shared.plans {
		if seen[other.Approval] {
			continue
		}
		if _, done := shared.results[other.Approval]; done || other.runKey() != key {
			continue
		}
		seen[other.Approval] = true
		group = append(group, other)
	}
	return group
}

func executeVerification(ctx context.Context, plan VerificationPlan, approval string, shared *SharedRuns) (VerificationResult, error) {
	if approval == "" || approval != plan.Approval {
		return VerificationResult{}, errors.New("BLOCKED: approval does not match the execution plan; run with --dry-run first")
	}
	if shared != nil {
		if result, ok := shared.results[plan.Approval]; ok {
			return result, nil
		}
	}
	group := shared.group(plan)
	results, err := executeGroup(ctx, group, shared)
	if shared != nil {
		if results != nil {
			shared.runs++
		}
		if err == nil {
			for i, item := range group {
				shared.results[item.Approval] = results[i]
			}
		}
	}
	if err != nil {
		return VerificationResult{}, err
	}
	return results[0], nil
}

// currentPlans prepares the plans again from the current project and
// confirms that none changed after approval.
func currentPlans(ctx context.Context, group []VerificationPlan) ([]VerificationPlan, error) {
	current := make([]VerificationPlan, len(group))
	var snapshot *verificationSnapshot
	if len(group) > 1 {
		var err error
		if snapshot, err = loadVerificationSnapshot(ctx, group[0].Root); err != nil {
			return nil, err
		}
	}
	for i, plan := range group {
		var err error
		if snapshot == nil {
			current[i], err = PrepareVerification(ctx, plan.Root, plan.Requirement, plan.Criterion, plan.Profile)
		} else {
			current[i], err = snapshot.plan(ctx, plan.Requirement, plan.Criterion, plan.Profile)
		}
		if err == nil && (current[i].Approval != plan.Approval || current[i].criterionID != plan.criterionID || current[i].database != plan.database) {
			err = errors.New("BLOCKED: execution plan changed after approval")
		}
		if err != nil && i > 0 {
			err = fmt.Errorf("%s / %s [%s] shares this run: %w", plan.Requirement, plan.Criterion, plan.Profile, err)
		}
		if err != nil {
			return nil, err
		}
	}
	if group[0].group != nil {
		GroupChecks(current)
		for i, item := range current {
			if item.group == nil || item.batchDigest() != group[i].batchDigest() {
				return nil, errors.New("BLOCKED: check group changed after approval")
			}
		}
	}
	return current, nil
}

// executeGroup runs the command of a group of plans once and records the
// outcome for every plan. It returns nil results when the command never started.
func executeGroup(ctx context.Context, group []VerificationPlan, shared *SharedRuns) ([]VerificationResult, error) {
	plan := group[0]
	db, err := openDatabase(plan.Root, plan.database, false)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var results []VerificationResult
	var capture *historyCapture
	err = databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		current, err := currentPlans(ctx, group)
		if err != nil {
			return err
		}
		started := time.Now()
		var result VerificationResult
		if current[0].Docker != nil {
			result, err = runDocker(ctx, current[0])
			if err != nil {
				return err
			}
		} else {
			result = runCommand(ctx, current[0])
		}
		results = make([]VerificationResult, len(group))
		revision, err := cleanRevision(ctx, plan.Root, plan.database)
		if err != nil {
			return fmt.Errorf("outcome %s was not recorded: %w", result.Outcome, err)
		}
		if revision != plan.Revision {
			return fmt.Errorf("outcome %s was not recorded because the revision changed", result.Outcome)
		}
		_, cfg, err := verificationConfiguration(plan.Root)
		if err != nil {
			return err
		}
		if err := migrate(ctx, conn, cfg.Project.Name); err != nil {
			return err
		}
		if shared != nil {
			capture = shared.history
		}
		if capture == nil {
			plans := current
			if shared != nil && len(shared.plans) > 0 {
				plans = shared.plans
			}
			capture, err = beginHistoryCapture(ctx, conn, cfg, plans, started)
			if err != nil {
				return err
			}
		}
		facts := make([]capturedEvidence, len(current))
		for i, item := range current {
			argv := item.Command
			if item.Docker != nil {
				argv = item.DisplayCommand()
			}
			command, err := json.Marshal(argv)
			if err != nil {
				return err
			}
			kind, origin := current[i].evidenceSource()
			portable, strict := current[i].contextHashes(cfg.Profiles[item.Profile])
			facts[i].context = historyContext{item.Approval, portable, strict}
			result := result.forCheck(item)
			results[i] = result
			if err := conn.QueryRowContext(ctx, `
				INSERT INTO verification_evidence
				  (criterion_id, revision, selector, profile, plan_hash, environment_hash, command_json, result, exit_code, duration_ms, evidence_type, evidence_origin,
				   evidence_uid, context_portable, context_strict, failure_kind, scan_json, mutation_json)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, lower(hex(randomblob(16))), ?, ?, ?, ?, ?)
				RETURNING id, evidence_uid`, item.criterionID, item.Revision, item.Selector, item.Profile, item.Approval,
				item.EnvironmentHash, string(command), result.Outcome, result.ExitCode, result.Duration.Milliseconds(), kind, origin,
				portable, strict, result.FailureKind, encodeScan(result.Scan), encodeMutation(result.Mutation)).Scan(&results[i].ID, &facts[i].uid); err != nil {
				return err
			}
		}
		return capture.store(ctx, conn, current, result, results, facts)
	})
	if err == nil && shared != nil {
		shared.history = capture
		capture.recorded += len(group)
	}
	return results, err
}

func runCommand(ctx context.Context, plan VerificationPlan) VerificationResult {
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(plan.TimeoutSeconds)*time.Second)
	defer cancel()
	command := plan.Command
	var reportDir string
	kind, writesReports := reportKinds[plan.ResultFormat]
	if writesReports {
		dir, err := os.MkdirTemp("", "vt-report-*")
		if err != nil {
			return VerificationResult{Outcome: "ERROR"}
		}
		reportDir = dir
		defer os.RemoveAll(reportDir)
		command = reportCommand(command, reportDir)
	}
	cmd := exec.CommandContext(runCtx, command[0], command[1:]...)
	cmd.Dir, cmd.Env = plan.Root, plan.environment
	stopWithChildren(cmd)
	if writesReports {
		cmd.Env = append(slices.Clone(cmd.Env), kind.variable+"="+reportDir)
	}
	var pytestReport string
	if plan.ResultFormat == "pytest" {
		file, err := os.CreateTemp("", "vt-pytest-*.json")
		if err != nil {
			return VerificationResult{Outcome: "ERROR"}
		}
		pytestReport = file.Name()
		defer os.Remove(pytestReport)
		if err := file.Close(); err != nil {
			return VerificationResult{Outcome: "ERROR"}
		}
		cmd.Env = append(slices.Clone(cmd.Env), "VT_PYTEST_REPORT="+pytestReport)
	}
	var output goTestOutput
	var diagnostics stderrTail
	if plan.ResultFormat == "go-test-json" || isScanner(plan.ResultFormat) {
		if isScanner(plan.ResultFormat) {
			output.limit = osvOutputLimit
			cmd.Stderr = &diagnostics
		} else {
			output.limit = plan.goOutputLimit()
		}
		cmd.Stdout = &output
		cmd.WaitDelay = time.Second
	}
	start := time.Now()
	err := cmd.Run()
	result := VerificationResult{Outcome: "ERROR", Duration: time.Since(start)}
	var exit *exec.ExitError
	switch {
	case err == nil:
		code := 0
		result.Outcome, result.ExitCode = "PASSED", &code
	case errors.Is(runCtx.Err(), context.DeadlineExceeded):
		result.Outcome = "TIMEOUT"
	case runCtx.Err() != nil:
		// Interrupted. On Windows a stopped process also ends with an exit code.
	case errors.As(err, &exit):
		code := exit.ExitCode()
		if code >= 0 {
			result.Outcome, result.ExitCode = "FAILED", &code
		}
	}
	if plan.ResultFormat == "go-test-json" && (result.Outcome == "PASSED" || result.Outcome == "FAILED") {
		result.readGoResults(plan, output)
	}
	if pytestReport != "" && result.ExitCode != nil {
		result.readPytestFile(plan, pytestReport)
	}
	if plan.ResultFormat == mutationFormat {
		reports, err := kind.readDirectory(reportDir)
		result.Outcome, result.Mutation = mutationOutcome(reports, err, plan, result.Outcome, result.ExitCode)
	}
	if plan.ResultFormat == "junit-xml" && result.ExitCode != nil {
		reports, err := kind.readDirectory(reportDir)
		if err != nil {
			result.Outcome = "ERROR"
		} else {
			result.readJUnitReports(plan, reports)
		}
	}
	if isScanner(plan.ResultFormat) {
		result.Outcome, result.Scan = scanOutcome(plan, result, output, diagnostics)
	}
	return result
}

// scanOutcome judges a native dependency scan. Without an exit status, such as after
// a timeout or a failed start, the run keeps its outcome and the summary says why.
func scanOutcome(plan VerificationPlan, result VerificationResult, output goTestOutput, diagnostics stderrTail) (string, *ScanSummary) {
	if plan.ResultFormat == "govulncheck" {
		return goScanOutcome(plan.Selector, result, output, diagnostics)
	}
	switch {
	case result.ExitCode != nil:
		root := plan.Root
		if plan.Docker != nil {
			root = "/work"
		}
		return osvOutcome(output.data.Bytes(), output.truncated, root, plan.Selector, *result.ExitCode, plan.MinimumSeverity, diagnostics.lastLine())
	case result.Outcome == "TIMEOUT":
		return result.Outcome, osvIncomplete(plan.MinimumSeverity, "the scan did not finish before the profile timeout")
	default:
		return result.Outcome, osvIncomplete(plan.MinimumSeverity, "the scanner did not start or did not exit normally")
	}
}
