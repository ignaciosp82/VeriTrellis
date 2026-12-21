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
	TimeoutSeconds  int
	Approval        string
	Docker          *DockerPlan `json:"docker,omitempty"`

	criterionID int64
	database    string
	environment []string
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
}

type resolvedProfile struct {
	verificationProfile
	command         []string
	binaryHash      string
	docker          *DockerPlan
	minimumSeverity string
}

func PrepareVerification(ctx context.Context, root, requirementID, criterionID, profileName string) (VerificationPlan, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return VerificationPlan{}, err
	}
	profile, err := resolveProfile(ctx, cfg, profileName)
	if err != nil {
		return VerificationPlan{}, err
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
	return root, cfg, nil
}

func baseProfile(cfg configuration, profile verificationProfile) resolvedProfile {
	resolved := resolvedProfile{verificationProfile: profile, command: slices.Clone(profile.Command)}
	if profile.ResultFormat == "osv-scanner" {
		resolved.minimumSeverity = cmp.Or(cfg.Security.MinimumSeverity, defaultMinimumSeverity)
	}
	return resolved
}

func resolveProfile(ctx context.Context, cfg configuration, name string) (resolvedProfile, error) {
	mode := cfg.Security.ExecutionMode
	if mode == "docker" && cfg.Security.AllowNetwork {
		return resolvedProfile{}, errors.New("BLOCKED: Docker execution requires allow_network = false")
	}
	if mode != "docker" && (mode != "local" || !cfg.Security.AllowNetwork) {
		return resolvedProfile{}, errors.New("BLOCKED: configure offline Docker execution or explicit trusted local mode")
	}
	profile, ok := cfg.Profiles[name]
	if !ok {
		return resolvedProfile{}, fmt.Errorf("unknown verification profile %q", name)
	}
	if len(profile.Command) == 0 || profile.Command[0] == "" || profile.TimeoutSeconds < 1 || profile.TimeoutSeconds > 86400 {
		return resolvedProfile{}, errors.New("profile requires a command and a timeout between 1 and 86400 seconds")
	}
	switch profile.ResultFormat {
	case "", "exit-code":
		profile.ResultFormat = "exit-code"
	case "go-test-json":
		pkg, test, ok := strings.Cut(profile.Selector, "::")
		if !ok || pkg == "" || test == "" {
			return resolvedProfile{}, errors.New("Go test selectors must use package::TestName")
		}
	case "pytest":
		if err := validatePytestProfile(profile); err != nil {
			return resolvedProfile{}, err
		}
	case "junit-xml":
		if err := validateJUnitProfile(profile); err != nil {
			return resolvedProfile{}, err
		}
	case "govulncheck":
		if !validModule(profile.Selector) {
			return resolvedProfile{}, errors.New("govulncheck selector must be the Go module path declared in go.mod")
		}
	case "osv-scanner":
		if err := validateOSVProfile(profile); err != nil {
			return resolvedProfile{}, err
		}
	default:
		return resolvedProfile{}, fmt.Errorf("unsupported result format %q", profile.ResultFormat)
	}
	if err := profile.validateEvidence(); err != nil {
		return resolvedProfile{}, err
	}
	resolved := baseProfile(cfg, profile)
	if mode == "docker" {
		docker, err := resolveDocker(ctx, profile.Image)
		if err != nil {
			return resolvedProfile{}, err
		}
		if profile.ResultFormat == "junit-xml" {
			docker.Bootstrap = junitDockerBootstrap
			docker.Flags = append(docker.Flags, "--env="+junitReportVariable+"="+junitDockerReportDir)
		}
		resolved.docker = docker
	} else {
		if profile.Image != "" {
			return resolvedProfile{}, errors.New("BLOCKED: a Docker image requires Docker execution mode")
		}
		command, binaryHash, err := resolveCommand(profile.Command, profile.ResultFormat == "pytest")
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
		MinimumSeverity: profile.minimumSeverity,
		MappingSources:  mappings, CriterionContent: criterion.Title + "\n" + criterion.Body,
		ExecutableHash: profile.binaryHash, EnvironmentHash: fingerprint(env), Platform: runtime.GOOS + "/" + runtime.GOARCH,
		Docker:      profile.docker,
		criterionID: criterion.rowID, database: database, environment: env,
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

func resolveCommand(args []string, preserveInvocation bool) ([]string, string, error) {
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
	file, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return nil, "", err
	}
	if preserveInvocation {
		path = invocation
	}
	return append([]string{path}, args[1:]...), hex.EncodeToString(digest.Sum(nil)), nil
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
// Plans of the same profile on the same snapshot with the same command,
// environment, selector, result format and timeout reuse the outcome of the
// first run; each criterion still receives its own evidence record.
type SharedRuns struct {
	results map[string]VerificationResult
	runs    int
}

func NewSharedRuns() *SharedRuns {
	return &SharedRuns{results: make(map[string]VerificationResult)}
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
	return fingerprint(struct {
		Root, Revision, Profile, Selector, ExecutableHash, EnvironmentHash, Platform, ResultFormat string
		Command, Environment                                                                       []string
		TimeoutSeconds                                                                             int
		Docker                                                                                     *DockerPlan
		MinimumSeverity                                                                            string `json:",omitempty"`
	}{plan.Root, plan.Revision, plan.Profile, plan.Selector, plan.ExecutableHash, plan.EnvironmentHash, plan.Platform, plan.ResultFormat,
		plan.Command, plan.environment, plan.TimeoutSeconds, plan.Docker, plan.MinimumSeverity})
}

func (shared *SharedRuns) lookup(key string) (VerificationResult, bool) {
	if shared == nil {
		return VerificationResult{}, false
	}
	result, ok := shared.results[key]
	return result, ok
}

func (shared *SharedRuns) store(key string, result VerificationResult) {
	if shared != nil {
		shared.results[key] = result
		shared.runs++
	}
}

func executeVerification(ctx context.Context, plan VerificationPlan, approval string, shared *SharedRuns) (VerificationResult, error) {
	if approval == "" || approval != plan.Approval {
		return VerificationResult{}, errors.New("BLOCKED: approval does not match the execution plan; run with --dry-run first")
	}
	db, err := openDatabase(plan.Root, plan.database, false)
	if err != nil {
		return VerificationResult{}, err
	}
	defer db.Close()
	var result VerificationResult
	err = databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		current, err := PrepareVerification(ctx, plan.Root, plan.Requirement, plan.Criterion, plan.Profile)
		if err != nil {
			return err
		}
		if current.Approval != approval || current.criterionID != plan.criterionID || current.database != plan.database {
			return errors.New("BLOCKED: execution plan changed after approval")
		}
		key := current.runKey()
		if previous, ok := shared.lookup(key); ok {
			result = previous
		} else {
			if current.Docker != nil {
				result, err = runDocker(ctx, current)
				if err != nil {
					return err
				}
			} else {
				result = runCommand(ctx, current)
			}
			shared.store(key, result)
		}
		revision, err := cleanRevision(ctx, plan.Root, plan.database)
		if err != nil {
			return fmt.Errorf("outcome %s was not recorded: %w", result.Outcome, err)
		}
		if revision != plan.Revision {
			return fmt.Errorf("outcome %s was not recorded because the revision changed", result.Outcome)
		}
		cfg, _, err := loadConfiguration(filepath.Join(plan.Root, ConfigFile), filepath.Base(plan.Root))
		if err != nil {
			return err
		}
		if err := migrate(ctx, conn, cfg.Project.Name); err != nil {
			return err
		}
		argv := plan.Command
		if plan.Docker != nil {
			argv = plan.DisplayCommand()
		}
		command, err := json.Marshal(argv)
		if err != nil {
			return err
		}
		kind, origin := current.evidenceSource()
		portable, strict := current.contextHashes(cfg.Profiles[plan.Profile])
		return conn.QueryRowContext(ctx, `
			INSERT INTO verification_evidence
			  (criterion_id, revision, selector, profile, plan_hash, environment_hash, command_json, result, exit_code, duration_ms, evidence_type, evidence_origin,
			   evidence_uid, context_portable, context_strict, failure_kind, scan_json)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, lower(hex(randomblob(16))), ?, ?, ?, ?)
			RETURNING id`, plan.criterionID, plan.Revision, plan.Selector, plan.Profile, plan.Approval,
			plan.EnvironmentHash, string(command), result.Outcome, result.ExitCode, result.Duration.Milliseconds(), kind, origin,
			portable, strict, result.FailureKind, encodeScan(result.Scan)).Scan(&result.ID)
	})
	return result, err
}

func runCommand(ctx context.Context, plan VerificationPlan) VerificationResult {
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(plan.TimeoutSeconds)*time.Second)
	defer cancel()
	command := plan.Command
	var junitReports string
	if plan.ResultFormat == "junit-xml" {
		dir, err := os.MkdirTemp("", "vt-junit-*")
		if err != nil {
			return VerificationResult{Outcome: "ERROR"}
		}
		junitReports = dir
		defer os.RemoveAll(junitReports)
		command = junitCommand(command, junitReports)
	}
	cmd := exec.CommandContext(runCtx, command[0], command[1:]...)
	cmd.Dir, cmd.Env = plan.Root, plan.environment
	if junitReports != "" {
		cmd.Env = append(slices.Clone(cmd.Env), junitReportVariable+"="+junitReports)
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
	case errors.As(err, &exit):
		code := exit.ExitCode()
		if code >= 0 {
			result.Outcome, result.ExitCode = "FAILED", &code
		}
	}
	if plan.ResultFormat == "go-test-json" && (result.Outcome == "PASSED" || result.Outcome == "FAILED") {
		result.Outcome = output.outcome(plan.Selector, result.Outcome)
	}
	if pytestReport != "" && result.ExitCode != nil {
		result.Outcome = pytestOutcome(pytestReport, plan.Selector, *result.ExitCode)
	}
	if junitReports != "" && result.ExitCode != nil {
		reports, err := readJUnitDirectory(junitReports)
		if err != nil {
			result.Outcome = "ERROR"
		} else {
			result.Outcome, result.FailureKind = junitOutcome(reports, plan.Selector, *result.ExitCode)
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
