package project

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

const (
	BundleSchema       = "veritrellis.evidence/v1"
	DefaultSigningKey  = "VT_EVIDENCE_SIGNING_KEY"
	bundleManifestName = "manifest.json"
	bundleSigName      = "manifest.sig"
	bundleRecordsName  = "evidence.json"
	maxBundleFile      = 32 << 20
	maxBundleSize      = 64 << 20
)

var (
	signingKeyReference = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	evidenceUID         = regexp.MustCompile(`^[0-9a-f]{32}$`)
	commitID            = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
	contextHashHex      = regexp.MustCompile(`^([0-9a-f]{64})?$`)
	// vt records times as strftime('%Y-%m-%dT%H:%M:%fZ'); a fixed width keeps them ordered as text.
	recordedAt = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$`)
	errDryRun  = errors.New("dry run")
)

type bundleManifest struct {
	Schema        string            `json:"schema"`
	Project       bundleProject     `json:"project"`
	Revision      string            `json:"revision"`
	CreatedAt     string            `json:"created_at"`
	Generator     string            `json:"generator"`
	Match         string            `json:"match_contexts"`
	Configuration map[string]string `json:"configuration"`
	Files         []bundleFile      `json:"files"`
}

type bundleProject struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type bundleFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type bundleSignature struct {
	Algorithm string `json:"algorithm"`
	PublicKey string `json:"public_key"`
	Signature string `json:"signature"`
}

type bundleRecords struct {
	Automated []bundleAutomated `json:"automated"`
	Manual    []bundleManual    `json:"manual"`
}

type bundleAutomated struct {
	UID             string `json:"uid"`
	Requirement     string `json:"requirement"`
	Criterion       string `json:"criterion"`
	Revision        string `json:"revision"`
	Selector        string `json:"selector"`
	Profile         string `json:"profile"`
	Result          string `json:"result"`
	FailureKind     string `json:"failure_kind,omitempty"`
	ExitCode        *int   `json:"exit_code,omitempty"`
	DurationMS      int64  `json:"duration_ms"`
	RecordedAt      string `json:"recorded_at"`
	EvidenceType    string `json:"evidence_type"`
	EvidenceOrigin  string `json:"evidence_origin"`
	ContextPortable string `json:"context_portable"`
	ContextStrict   string `json:"context_strict"`
	// Scan carries the findings of native scanner evidence.
	Scan *ScanSummary `json:"scan,omitempty"`
	// Mutation carries the report of mutation testing evidence.
	Mutation *MutationSummary `json:"mutation,omitempty"`
}

type bundleManual struct {
	UID         string `json:"uid"`
	Requirement string `json:"requirement"`
	Criterion   string `json:"criterion"`
	Revision    string `json:"revision"`
	ContextHash string `json:"context_hash"`
	Author      string `json:"author"`
	Description string `json:"description"`
	Result      string `json:"result"`
	RecordedAt  string `json:"recorded_at"`
}

type ExportOptions struct {
	Revision  string
	Output    string
	KeyEnv    string
	Generator string
}

type ExportResult struct {
	Revision   string
	Output     string
	Signer     string
	Automated  int
	Manual     int
	Historical int
	Skipped    int
}

type ImportOptions struct {
	Path   string
	DryRun bool
}

type ImportResult struct {
	Revision   string
	Signer     string
	Bundle     string
	Automated  int
	Manual     int
	Duplicates int
	DryRun     bool
}

// ExportEvidence writes a signed bundle with the evidence recorded for one commit.
func ExportEvidence(ctx context.Context, root string, options ExportOptions) (ExportResult, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return ExportResult{}, err
	}
	if cfg.Project.ID == "" {
		suggestion, _ := newProjectID()
		return ExportResult{}, fmt.Errorf("evidence bundles need a stable project identity; add id = %q to the [project] table of %s and commit it", suggestion, ConfigFile)
	}
	if options.KeyEnv == "" {
		options.KeyEnv = DefaultSigningKey
	}
	if !signingKeyReference.MatchString(options.KeyEnv) {
		return ExportResult{}, errors.New("--key-env requires an environment variable name")
	}
	secret, ok := os.LookupEnv(options.KeyEnv)
	if !ok || secret == "" {
		return ExportResult{}, errors.New("set the signing key environment variable to a key created with vt evidence keygen")
	}
	key, err := parsePrivateKey(secret)
	if err != nil {
		return ExportResult{}, err
	}
	if options.Output == "" {
		return ExportResult{}, errors.New("an output file is required")
	}
	if options.Revision == "" {
		options.Revision = "HEAD"
	}
	revision, err := resolveCommit(ctx, root, options.Revision)
	if err != nil {
		return ExportResult{}, err
	}
	if err := upgradeDatabase(ctx, root, cfg); err != nil {
		return ExportResult{}, err
	}
	items, err := readCheckedRequirements(ctx, root, cfg.Storage.Database, true, nil, nil)
	if err != nil {
		return ExportResult{}, err
	}
	current, _ := cleanRevision(ctx, root, cfg.Storage.Database)
	mappings := cfg.Paths.Mappings
	var docs mappingSet
	if current == revision {
		docs, err = loadMappings(root, mappings)
		if err != nil {
			return ExportResult{}, err
		}
	} else {
		content, err := readGitBlob(ctx, root, revision+":"+ConfigFile, maxBundleFile)
		if err != nil {
			return ExportResult{}, err
		}
		var historical configuration
		if err := unmarshalTOML(content, &historical); err != nil {
			return ExportResult{}, err
		}
		mappings = historical.Paths.Mappings
	}

	// Evidence recorded before context hashes existed can only be described when it is
	// still current in this clean workspace.
	env := verificationEnvironment()
	profiles := make(map[string]resolvedProfile)

	result := ExportResult{Revision: revision, Output: options.Output, Signer: formatPublicKey(key.Public().(ed25519.PublicKey))}
	records := bundleRecords{Automated: []bundleAutomated{}, Manual: []bundleManual{}}
	for _, item := range items {
		if current == revision {
			if err := attachTestLinks(docs, &item); err != nil {
				return ExportResult{}, err
			}
		}

		for _, criterion := range item.Criteria {
			stable := !strings.HasPrefix(item.ID, localPrefix) && !strings.HasPrefix(criterion.ID, localPrefix)
			for _, evidence := range criterion.Evidence {
				if evidence.Revision != revision {
					continue
				}
				if !stable || evidence.ImportedFrom != "" {
					result.Skipped++
					continue
				}
				portable, strict := evidence.contextPortable, evidence.contextStrict
				if portable == "" && current == revision {
					profile, loaded := profiles[evidence.profile]
					if !loaded {
						profile, _ = resolveProfile(ctx, cfg, evidence.profile)
						profiles[evidence.profile] = profile
					}
					if len(profile.command) > 0 {
						plan, err := buildVerificationPlan(root, revision, cfg.Storage.Database, item, criterion, evidence.profile, profile, env)
						if err == nil && plan.Approval == evidence.planHash {
							portable, strict = plan.contextHashes(cfg.Profiles[evidence.profile])
						}
					}
				}
				if portable == "" {
					result.Historical++
				}
				records.Automated = append(records.Automated, bundleAutomated{
					UID: evidence.uid, Requirement: item.ID, Criterion: criterion.ID, Revision: revision,
					Selector: evidence.Selector, Profile: evidence.profile, Result: evidence.Result,
					FailureKind: evidence.FailureKind, ExitCode: evidence.exitCode, DurationMS: evidence.durationMS, RecordedAt: evidence.Recorded,
					EvidenceType: evidence.evidenceType, EvidenceOrigin: evidence.origin,
					ContextPortable: portable, ContextStrict: strict, Scan: evidence.Scan, Mutation: evidence.Mutation,
				})
			}
			for _, review := range criterion.ManualEvidence {
				if review.Revision != revision {
					continue
				}
				if !stable || review.ImportedFrom != "" {
					result.Skipped++
					continue
				}
				records.Manual = append(records.Manual, bundleManual{
					UID: review.uid, Requirement: item.ID, Criterion: criterion.ID, Revision: revision,
					ContextHash: review.contextHash, Author: review.Author, Description: review.Description,
					Result: review.Result, RecordedAt: review.Recorded,
				})
			}
		}
	}
	if len(records.Automated)+len(records.Manual) == 0 {
		return ExportResult{}, fmt.Errorf("no exportable evidence is recorded for %s", revision)
	}
	for _, record := range records.Automated {
		if record.UID == "" {
			return ExportResult{}, errors.New("evidence has no stable identifier; run a write command such as vt requirements import --apply to upgrade the database")
		}
	}
	for _, record := range records.Manual {
		if record.UID == "" {
			return ExportResult{}, errors.New("evidence has no stable identifier; run a write command such as vt requirements import --apply to upgrade the database")
		}
	}
	if err := validateRecords(records, revision); err != nil {
		return ExportResult{}, fmt.Errorf("cannot export evidence: %w", err)
	}
	result.Automated, result.Manual = len(records.Automated), len(records.Manual)

	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return ExportResult{}, err
	}
	digest := sha256.Sum256(data)
	manifest := bundleManifest{
		Schema: BundleSchema, Project: bundleProject{ID: cfg.Project.ID, Name: cfg.Project.Name}, Revision: revision,
		CreatedAt: time.Now().UTC().Format(time.RFC3339), Generator: options.Generator, Match: "portable,strict",
		Configuration: map[string]string{},
		Files:         []bundleFile{{Path: bundleRecordsName, SHA256: hex.EncodeToString(digest[:]), Size: int64(len(data))}},
	}
	// Fingerprint the configuration of the exported commit, not of the working tree.
	for _, path := range append([]string{ConfigFile}, mappings...) {
		path = filepath.ToSlash(path)
		content, err := readGitBlob(ctx, root, revision+":"+path, maxBundleFile)
		if err != nil {
			return ExportResult{}, fmt.Errorf("%s is not committed at %s", path, shortRevision(revision))
		}
		sum := sha256.Sum256(content)
		manifest.Configuration[path] = hex.EncodeToString(sum[:])
	}
	manifestData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return ExportResult{}, err
	}
	signature, err := json.MarshalIndent(bundleSignature{
		Algorithm: "ed25519", PublicKey: result.Signer,
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, manifestData)),
	}, "", "  ")
	if err != nil {
		return ExportResult{}, err
	}
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for _, entry := range []struct {
		name string
		data []byte
	}{{bundleManifestName, manifestData}, {bundleSigName, signature}, {bundleRecordsName, data}} {
		if err := checkBundleLimits(len(entry.data), 0); err != nil {
			return ExportResult{}, err
		}
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		header.SetMode(0o644)
		file, err := writer.CreateHeader(header)
		if err != nil {
			return ExportResult{}, err
		}
		if _, err := file.Write(entry.data); err != nil {
			return ExportResult{}, err
		}
	}
	if err := writer.Close(); err != nil {
		return ExportResult{}, err
	}
	if err := checkBundleLimits(0, archive.Len()); err != nil {
		return ExportResult{}, err
	}
	output, err := filepath.Abs(options.Output)
	if err != nil {
		return ExportResult{}, err
	}
	if err := publishConfiguration(output, archive.Bytes()); err != nil {
		if errors.Is(err, os.ErrExist) {
			return ExportResult{}, fmt.Errorf("%s already exists", options.Output)
		}
		return ExportResult{}, err
	}
	return result, nil
}

// ImportEvidence validates a bundle against the project's trust policy and records its
// evidence in one transaction. It never runs verification commands.
func ImportEvidence(ctx context.Context, root string, options ImportOptions) (ImportResult, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return ImportResult{}, err
	}
	if err := checkCommittedPolicy(ctx, root, cfg); err != nil {
		return ImportResult{}, err
	}
	files, err := readBundle(options.Path)
	if err != nil {
		return ImportResult{}, err
	}
	var signature bundleSignature
	if err := strictJSON(files[bundleSigName], &signature); err != nil || signature.Algorithm != "ed25519" {
		return ImportResult{}, errors.New("REJECTED: the bundle signature is malformed")
	}
	signer := ""
	for _, name := range sortedKeys(cfg.Evidence.Trust.Keys) {
		trusted, _ := parsePublicKey(cfg.Evidence.Trust.Keys[name])
		if formatPublicKey(trusted) == strings.TrimSpace(signature.PublicKey) {
			signer = name
			break
		}
	}
	if signer == "" {
		return ImportResult{}, errors.New("REJECTED: the signer is not listed under evidence.trust.keys")
	}
	raw, err := base64.StdEncoding.DecodeString(signature.Signature)
	key, _ := parsePublicKey(signature.PublicKey)
	if err != nil || !ed25519.Verify(key, files[bundleManifestName], raw) {
		return ImportResult{}, errors.New("REJECTED: the manifest signature is invalid")
	}
	var manifest bundleManifest
	if err := strictJSON(files[bundleManifestName], &manifest); err != nil {
		return ImportResult{}, errors.New("REJECTED: malformed manifest")
	}
	if manifest.Schema != BundleSchema {
		return ImportResult{}, errors.New("REJECTED: unsupported bundle schema")
	}
	if cfg.Project.ID == "" || manifest.Project.ID != cfg.Project.ID {
		return ImportResult{}, errors.New("REJECTED: the bundle belongs to another project")
	}
	if !commitID.MatchString(manifest.Revision) {
		return ImportResult{}, errors.New("REJECTED: the bundle revision is not a full commit ID")
	}
	if len(manifest.Files) != 1 || manifest.Files[0].Path != bundleRecordsName {
		return ImportResult{}, errors.New("REJECTED: the manifest must describe exactly evidence.json")
	}
	digest := sha256.Sum256(files[bundleRecordsName])
	if manifest.Files[0].SHA256 != hex.EncodeToString(digest[:]) || manifest.Files[0].Size != int64(len(files[bundleRecordsName])) {
		return ImportResult{}, errors.New("REJECTED: evidence.json does not match the signed digest")
	}
	if resolved, err := resolveCommit(ctx, root, manifest.Revision); err != nil || resolved != manifest.Revision {
		return ImportResult{}, fmt.Errorf("REJECTED: commit %s is not present in this repository; fetch it first", manifest.Revision)
	}
	var records bundleRecords
	if err := strictJSON(files[bundleRecordsName], &records); err != nil {
		return ImportResult{}, errors.New("REJECTED: malformed evidence.json")
	}
	if err := validateRecords(records, manifest.Revision); err != nil {
		return ImportResult{}, fmt.Errorf("REJECTED: %w", err)
	}
	manifestDigest := sha256.Sum256(files[bundleManifestName])
	result := ImportResult{Revision: manifest.Revision, Signer: signer, Bundle: hex.EncodeToString(manifestDigest[:]), DryRun: options.DryRun}
	origin := signer + "@" + result.Bundle[:12]

	db, err := openDatabase(root, cfg.Storage.Database, false)
	if err != nil {
		return ImportResult{}, err
	}
	defer db.Close()
	err = databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		if version < 2 {
			return errors.New("import requirements with vt requirements import --apply first")
		}
		if err := migrate(ctx, conn, cfg.Project.Name); err != nil {
			return err
		}
		for _, record := range records.Automated {
			if err := rejectUIDCollision(ctx, conn, "SELECT EXISTS(SELECT 1 FROM manual_evidence WHERE evidence_uid IN (?1, CAST(?1 AS BLOB))) OR EXISTS(SELECT 1 FROM verification_evidence WHERE evidence_uid=CAST(?1 AS BLOB))", record.UID); err != nil {
				return err
			}
			criterion, err := criterionRow(ctx, conn, record.Requirement, record.Criterion)
			if err != nil {
				return err
			}
			// A local pre-context row can acquire reconstructed hashes at
			// export. Never apply this exception to an imported record.
			var same bool
			err = conn.QueryRowContext(ctx, `SELECT criterion_id=? AND revision=? AND selector=? AND profile=?
 AND result=? AND failure_kind=? AND scan_json=? AND mutation_json=? AND exit_code IS ?
 AND duration_ms=? AND recorded_at=? AND evidence_type=? AND evidence_origin=?
 AND ((context_portable=? AND context_strict=?) OR (imported_from='' AND context_portable='' AND context_strict=''))
 FROM verification_evidence WHERE evidence_uid=?`, criterion, record.Revision, record.Selector, record.Profile,
				record.Result, record.FailureKind, encodeScan(record.Scan), encodeMutation(record.Mutation), record.ExitCode,
				record.DurationMS, record.RecordedAt, record.EvidenceType, record.EvidenceOrigin,
				record.ContextPortable, record.ContextStrict, record.UID).Scan(&same)
			if err == nil {
				if !same {
					return fmt.Errorf("REJECTED: evidence %s conflicts with a different local record", record.UID)
				}
				result.Duplicates++
				continue
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			var id any // NULL requests SQLite's ordinary INTEGER PRIMARY KEY allocation.
			if shortHistoryKey {
				next, err := reserveEvidenceIDs(ctx, conn, 1)
				if err != nil {
					return err
				}
				id = next
			}
			if err := historyWriteOne(conn.ExecContext(ctx, `
				INSERT INTO verification_evidence
				  (id, criterion_id, revision, selector, profile, plan_hash, environment_hash, command_json, result, exit_code, duration_ms, recorded_at,
				   evidence_type, evidence_origin, evidence_uid, context_portable, context_strict, imported_from, failure_kind, scan_json, mutation_json)
				VALUES (?, ?, ?, ?, ?, '', '', '[]', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				id, criterion, record.Revision, record.Selector, record.Profile, record.Result, record.ExitCode, record.DurationMS, record.RecordedAt,
				record.EvidenceType, record.EvidenceOrigin, record.UID, record.ContextPortable, record.ContextStrict, origin, record.FailureKind,
				encodeScan(record.Scan), encodeMutation(record.Mutation))); err != nil {
				return err
			}
			result.Automated++
		}
		for _, record := range records.Manual {
			if err := rejectUIDCollision(ctx, conn, "SELECT EXISTS(SELECT 1 FROM verification_evidence WHERE evidence_uid IN (?1, CAST(?1 AS BLOB))) OR EXISTS(SELECT 1 FROM manual_evidence WHERE evidence_uid=CAST(?1 AS BLOB))", record.UID); err != nil {
				return err
			}
			criterion, err := criterionRow(ctx, conn, record.Requirement, record.Criterion)
			if err != nil {
				return err
			}
			var same bool
			err = conn.QueryRowContext(ctx, `SELECT criterion_id=? AND revision=? AND context_hash=? AND result=?
 AND author=? AND description=? AND recorded_at=? FROM manual_evidence WHERE evidence_uid=?`,
				criterion, record.Revision, record.ContextHash, record.Result, record.Author, record.Description, record.RecordedAt, record.UID).Scan(&same)
			if err == nil {
				if !same {
					return fmt.Errorf("REJECTED: review %s conflicts with a different local record", record.UID)
				}
				result.Duplicates++
				continue
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if err := historyWriteOne(conn.ExecContext(ctx, `
				INSERT INTO manual_evidence (criterion_id, revision, context_hash, author, description, result, recorded_at, evidence_uid, imported_from)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				criterion, record.Revision, record.ContextHash, record.Author, record.Description, record.Result, record.RecordedAt, record.UID, origin)); err != nil {
				return err
			}
			result.Manual++
		}
		if options.DryRun {
			return errDryRun
		}
		return nil
	})
	if err != nil && !errors.Is(err, errDryRun) {
		return ImportResult{}, err
	}
	return result, nil
}

// Bundle UIDs share a namespace across evidence kinds. Reject binary aliases and check the other
// table inside the same write transaction as the duplicate check and insert.
func rejectUIDCollision(ctx context.Context, conn *sql.Conn, query, uid string) error {
	var exists bool
	if err := conn.QueryRowContext(ctx, query, uid).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("REJECTED: evidence %s conflicts with an existing evidence identity", uid)
	}
	return nil
}

// upgradeDatabase adds stable evidence identifiers to databases created by older releases.
func upgradeDatabase(ctx context.Context, root string, cfg configuration) error {
	db, err := openDatabase(root, cfg.Storage.Database, false)
	if err != nil {
		return err
	}
	defer db.Close()
	return databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil || version >= schemaVersion {
			return err
		}
		if version < 2 {
			return errors.New("import requirements with vt requirements import --apply first")
		}
		return migrate(ctx, conn, cfg.Project.Name)
	})
}

func checkBundleLimits(entry, archive int) error {
	if entry > maxBundleFile {
		return errors.New("evidence bundle entry exceeds 32 MiB")
	}
	if archive > maxBundleSize {
		return errors.New("evidence bundle exceeds 64 MiB")
	}
	return nil
}

func readBundle(path string) (map[string][]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxBundleSize {
		return nil, errors.New("REJECTED: the bundle must be a regular file of at most 64 MiB")
	}
	reader, err := zip.OpenReader(path)
	// ErrInsecurePath can return an open reader together with the error.
	if reader != nil {
		defer reader.Close()
	}
	if errors.Is(err, zip.ErrInsecurePath) {
		return nil, errors.New("REJECTED: unexpected bundle entry")
	}
	if err != nil {
		return nil, fmt.Errorf("REJECTED: not a ZIP bundle: %w", err)
	}
	files := make(map[string][]byte)
	for _, entry := range reader.File {
		switch entry.Name {
		case bundleManifestName, bundleSigName, bundleRecordsName:
		default:
			return nil, errors.New("REJECTED: unexpected bundle entry")
		}
		if _, seen := files[entry.Name]; seen {
			return nil, fmt.Errorf("REJECTED: duplicate bundle entry %q", entry.Name)
		}
		if !entry.Mode().IsRegular() || entry.UncompressedSize64 > maxBundleFile {
			return nil, fmt.Errorf("REJECTED: bundle entry %q must be a regular file of at most 32 MiB", entry.Name)
		}
		file, err := entry.Open()
		if err != nil {
			return nil, fmt.Errorf("REJECTED: %w", err)
		}
		data, err := io.ReadAll(io.LimitReader(file, maxBundleFile+1))
		file.Close()
		if err != nil {
			return nil, fmt.Errorf("REJECTED: %w", err)
		}
		if len(data) > maxBundleFile {
			return nil, fmt.Errorf("REJECTED: bundle entry %q is too large", entry.Name)
		}
		files[entry.Name] = data
	}
	for _, name := range []string{bundleManifestName, bundleSigName, bundleRecordsName} {
		if _, ok := files[name]; !ok {
			return nil, fmt.Errorf("REJECTED: the bundle has no %s", name)
		}
	}
	return files, nil
}

func validateRecords(records bundleRecords, revision string) error {
	seen := make(map[string]bool)
	check := func(uid, requirement, criterion, recordRevision, recorded string) error {
		if !evidenceUID.MatchString(uid) || seen[uid] {
			return errors.New("invalid or repeated evidence identifier")
		}
		seen[uid] = true
		if requirement == "" || criterion == "" || strings.HasPrefix(requirement, localPrefix) || strings.HasPrefix(criterion, localPrefix) {
			return fmt.Errorf("evidence %s has no stable requirement and criterion IDs", uid)
		}
		if recordRevision != revision {
			return fmt.Errorf("evidence %s belongs to another revision", uid)
		}
		if _, err := time.Parse("2006-01-02T15:04:05.000Z", recorded); err != nil || !recordedAt.MatchString(recorded) {
			return fmt.Errorf("evidence %s has an invalid timestamp", uid)
		}
		return nil
	}
	for _, record := range records.Automated {
		if err := check(record.UID, record.Requirement, record.Criterion, record.Revision, record.RecordedAt); err != nil {
			return err
		}
		if !slices.Contains([]string{"PASSED", "FAILED", "SKIPPED", "TIMEOUT", "ERROR"}, record.Result) ||
			!validFailureKind(record.Result, record.FailureKind) || !validScan(record.Scan, record.Result) || (record.Scan != nil && record.Scan.Go != nil && record.Scan.Go.Module != record.Selector) ||
			!validMutation(record.Mutation, record.Selector, record.Result) || record.Selector == "" || record.Profile == "" || record.DurationMS < 0 ||
			!contextHashHex.MatchString(record.ContextPortable) || !contextHashHex.MatchString(record.ContextStrict) {
			return fmt.Errorf("evidence %s is malformed", record.UID)
		}
		probe := verificationProfile{EvidenceType: record.EvidenceType, EvidenceOrigin: record.EvidenceOrigin}
		if probe.EvidenceType == "unclassified" {
			probe.EvidenceType = ""
		}
		if probe.EvidenceOrigin == "unknown" {
			probe.EvidenceOrigin = ""
		}
		if record.EvidenceType == "" || record.EvidenceOrigin == "" || probe.validateEvidence() != nil {
			return fmt.Errorf("evidence %s has an unsupported classification", record.UID)
		}
	}
	for _, record := range records.Manual {
		if err := check(record.UID, record.Requirement, record.Criterion, record.Revision, record.RecordedAt); err != nil {
			return err
		}
		if (record.Result != "PASSED" && record.Result != "FAILED") || strings.TrimSpace(record.Author) == "" ||
			strings.TrimSpace(record.Description) == "" || !contextHashHex.MatchString(record.ContextHash) || record.ContextHash == "" {
			return fmt.Errorf("review %s is malformed", record.UID)
		}
	}
	return nil
}

func criterionRow(ctx context.Context, conn *sql.Conn, requirement, criterion string) (int64, error) {
	var row int64
	err := conn.QueryRowContext(ctx, `
		SELECT c.id FROM criterion c JOIN requirement r ON r.id = c.requirement_id
		WHERE r.external_id = ? AND c.external_id = ?`, requirement, criterion).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errors.New("REJECTED: a criterion is not imported here; run vt requirements import --apply on the bundle's revision first")
	}
	return row, err
}

func strictJSON(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing data")
	}
	return nil
}

func sortedKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func resolveCommit(ctx context.Context, root, revision string) (string, error) {
	if strings.HasPrefix(revision, "-") {
		return "", fmt.Errorf("invalid revision %q", revision)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-c", "core.fsmonitor=false", "rev-parse", "--verify", "--quiet", "--end-of-options", revision+"^{commit}")
	cmd.Dir = root
	cmd.Env = gitReadEnvironment(ctx, root)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("cannot resolve revision %q%s", revision, shallowHint(ctx, root))
	}
	return strings.TrimSpace(string(output)), nil
}

var errPolicyMismatch = errors.New("REJECTED: project identity and trust must match the committed evidence policy")

func checkCommittedPolicy(ctx context.Context, root string, cfg configuration) error {
	head, err := resolveCommit(ctx, root, "HEAD")
	if err != nil {
		return err
	}
	data, err := readGitBlob(ctx, root, head+":./"+ConfigFile, maxBundleFile)
	if err != nil {
		return errors.New("REJECTED: cannot read committed evidence policy")
	}
	committed, err := parseConfiguration(data, filepath.Base(root))
	if err != nil {
		return errors.New("REJECTED: cannot parse committed evidence policy")
	}
	if committed.Project.ID != cfg.Project.ID || committed.matchMode() != cfg.matchMode() || !maps.Equal(committed.Evidence.Trust.Keys, cfg.Evidence.Trust.Keys) {
		return errPolicyMismatch
	}
	return nil
}
