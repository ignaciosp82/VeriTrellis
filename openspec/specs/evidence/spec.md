# Evidence

## Purpose

Record verification outcomes, assess their validity for the current context and move them between workspaces (CA-004, CA-005, CA-007, CA-010, CA-015).

## Requirements

### Requirement: EVD-001 Record outcomes against a verification context

VeriTrellis SHALL retain normalized outcomes linked to the applicable criteria, revision, profile, and environment.

#### Scenario: EVD-001-01 Record a passing test

- **GIVEN** an approved mapped test on a clean Git tree
- **WHEN** the test passes
- **THEN** the evidence identifies the test, criterion, exact commit, outcome, and verification context

#### Scenario: EVD-001-02 Record a failing test

- **GIVEN** an approved mapped test on a clean Git tree
- **WHEN** the test fails
- **THEN** the evidence records the failure and the current requirement state is `FAILED`

#### Scenario: EVD-001-03 Agree with the user's Git status

- **GIVEN** a user whose Git settings ignore a file, convert line endings or trust a directory
- **WHEN** vt checks that the worktree is clean
- **THEN** it applies those settings and no other user setting, and an unclean worktree is reported with the names of its files

#### Scenario: EVD-001-04 Read evidence after an interrupted write

- **GIVEN** a database whose last write was cut off
- **WHEN** a command reads it
- **THEN** the command sees the last complete state

### Requirement: EVD-002 Exclude stale evidence from current conformity

VeriTrellis SHALL treat evidence as current only when it matches the revision, criterion version, mapping, profile, and environment.

#### Scenario: EVD-002-01 Keep historical evidence after changes

- **GIVEN** a criterion verified on an earlier commit
- **WHEN** the user queries the criterion on a newer commit before rerunning verification
- **THEN** the earlier evidence remains visible in history and is excluded from current conformity

#### Scenario: EVD-002-02 Reject commit attribution for a dirty tree

- **GIVEN** uncommitted changes to the code under test
- **WHEN** the user requests verification for the current commit
- **THEN** no new result is presented as current evidence for that commit

### Requirement: EVD-003 Include manual reviews in conformity

VeriTrellis SHALL require current satisfactory evidence for every criterion before returning `VERIFIED`.

#### Scenario: EVD-003-01 Wait for manual review

- **GIVEN** passing current evidence for all automated criteria and one outstanding manual criterion
- **WHEN** the requirement is evaluated
- **THEN** the manual criterion is shown as pending and the requirement is `PARTIALLY_VERIFIED`

#### Scenario: EVD-003-02 Complete manual review

- **GIVEN** a pending manual criterion and all other criteria satisfied with no blocking issues
- **WHEN** the user records an authorized satisfactory review with `vt evidence add-manual`
- **THEN** the review stores its author, date, description, and context and the requirement becomes `VERIFIED`

### Requirement: EVD-004 Evaluate states deterministically

VeriTrellis SHALL return the same states and metrics for identical verification contexts and normalized inputs.

#### Scenario: EVD-004-01 Preserve failure precedence

- **GIVEN** a requirement with one current failed check and another blocked check
- **WHEN** the same inputs are evaluated in different orders
- **THEN** each evaluation returns `FAILED` and preserves both individual outcomes

#### Scenario: EVD-004-02 Require every profile that ran to pass

- **GIVEN** a test with current evidence under two profiles
- **WHEN** the latest attempt of one passed and that of the other failed, was skipped, timed out or ended in an error
- **THEN** the criterion is `FAILED` after a failure and `PENDING` otherwise

### Requirement: EVD-005 Display historical evidence

`vt requirement <id>` SHALL display recorded generic check evidence with its criterion and analyzed commit.

#### Scenario: EVD-005-01 Inspect an approved result

- **GIVEN** a mapped criterion with an approved generic check on a clean Git revision
- **WHEN** the check completes and the user queries the requirement
- **THEN** the CLI displays the normalized outcome, selector, and analyzed commit as historical evidence

### Requirement: EVD-006 Report current conformity

`vt status` SHALL summarize criterion and requirement states from evidence matching the current verification plan.

#### Scenario: EVD-006-01 Report mixed verification

- **GIVEN** a requirement with one criterion supported by a current pass and another criterion without current evidence
- **WHEN** the user runs `vt status`
- **THEN** the requirement is `PARTIALLY_VERIFIED` and the summary identifies the verified and pending criteria

#### Scenario: EVD-006-02 Exclude a pass after a revision change

- **GIVEN** a criterion verified at a previous commit with no evidence at the current commit
- **WHEN** the user runs `vt status --format json`
- **THEN** the criterion is pending and the previous pass is excluded from verified metrics

#### Scenario: EVD-006-03 Prefer the latest matching outcome

- **GIVEN** a pass followed by a failure for the same check and current verification plan
- **WHEN** the user queries status
- **THEN** the current failure is reflected in the requirement state

#### Scenario: EVD-006-04 Read long histories through an index

- **GIVEN** a schema 9 database with many automated and manual records per criterion
- **WHEN** a command that writes upgrades it and the user then queries status
- **THEN** the database is at schema 10, evidence is looked up by criterion, recording time and ID without a full scan or sort, and status lists the same evidence in the same newest-first order as before the upgrade, also when a read-only command opens the database before the upgrade

#### Scenario: EVD-006-05 Preserve mixed evidence on reimport

- **GIVEN** a passing automated check and a pending manual scenario under one requirement
- **WHEN** the operator reapplies the same import before and after the manual pass
- **THEN** status and JSON retain both scenarios, and the 100% gate stays indeterminate until both pass

### Requirement: EVD-007 Record revision-bound manual reviews

VeriTrellis SHALL store the author, description, outcome, and timestamp of an explicit review of a configured manual criterion on a clean Git revision.

#### Scenario: EVD-007-01 Record a manual review

- **GIVEN** a criterion configured with `manual: true` and an initialized, clean Git worktree
- **WHEN** the operator runs `vt evidence add-manual` with the requirement, criterion, author, description, and result
- **THEN** the CLI records a review for the current commit and exposes it in the criterion's history

#### Scenario: EVD-007-02 Reject a manual review of an automated criterion

- **GIVEN** a criterion configured with automated test links
- **WHEN** the operator attempts to register a manual review for it
- **THEN** the CLI rejects the review without writing evidence

#### Scenario: EVD-007-03 Supersede an earlier review

- **GIVEN** a satisfactory manual review followed by an unsatisfactory review for the same criterion and context
- **WHEN** the operator queries status
- **THEN** the criterion is `FAILED` and both reviews remain visible in its history

### Requirement: EVD-008 Move evidence between workspaces

VeriTrellis SHALL export the evidence of one commit as a signed bundle and import it only under the project's committed trust policy, without running commands.

#### Scenario: EVD-008-01 Round-trip a signed bundle

- **GIVEN** automated and manual evidence recorded for a commit and a signing key listed under `evidence.trust.keys`
- **WHEN** the user exports the bundle and imports it into a clean clone of the same project
- **THEN** the clone records the evidence with its signer and bundle, and status reports it as current when its context matches

#### Scenario: EVD-008-02 Reimport without duplicates

- **GIVEN** a bundle that was already imported, or that was exported from the same database
- **WHEN** the user imports it again
- **THEN** no record is added and the existing records are counted as already present

#### Scenario: EVD-008-03 Reject untrusted or altered bundles

- **GIVEN** a bundle with altered evidence, an unexpected or traversing entry, an unlisted signer, another project ID or an unknown commit
- **WHEN** the user imports it
- **THEN** the import is rejected with the reason and no evidence is written

#### Scenario: EVD-008-04 Keep evidence historical when the context differs

- **GIVEN** imported automated evidence recorded with another executable
- **WHEN** the trust policy uses `strict` matching
- **THEN** the evidence remains in history but is excluded from current conformity, while `portable` matching counts it

#### Scenario: EVD-008-05 Require a stable project identity

- **GIVEN** a configuration without `project.id`
- **WHEN** the user exports evidence
- **THEN** the export fails and suggests an identity to commit

#### Scenario: EVD-008-06 Order imported evidence by when it was recorded

- **GIVEN** a bundle with a failure recorded before a local pass of the same check and commit
- **WHEN** the user imports the bundle after the local run
- **THEN** status and the trend both report the newer local pass, and a bundle whose timestamps are not in the millisecond format vt records is rejected

#### Scenario: EVD-008-07 Fingerprint the exported commit's configuration

- **GIVEN** a working tree with an uncommitted edit to `veritrellis.toml`
- **WHEN** the user exports the evidence of the committed revision
- **THEN** the manifest fingerprints the configuration and mappings as committed at that revision

### Requirement: EVD-009 Track verification across revisions

`vt history --trend` SHALL summarize the recorded verification of each requirement along the first-parent ancestry of HEAD, without executing checks or changing the database.

#### Scenario: EVD-009-01 Show a regression and a recovery

- **GIVEN** a check that passed on one commit, failed on the next and passed again on the third
- **WHEN** the user runs `vt history --trend`
- **THEN** the trend lists the three revisions oldest first with verified over total, one regression on the second and one recovery on the third

#### Scenario: EVD-009-02 Show missing evidence as a gap

- **GIVEN** a commit without recorded evidence between two verified commits
- **WHEN** the user runs `vt history --trend`
- **THEN** that revision is marked as a gap and no regression or recovery is inferred across it

#### Scenario: EVD-009-03 Count each check once per revision

- **GIVEN** several attempts of the same check on one commit
- **WHEN** the user runs `vt history --trend --format json`
- **THEN** only the latest attempt decides the state, counts do not grow, and the deciding evidence ID is listed

#### Scenario: EVD-009-04 Track scope changes

- **GIVEN** a requirement imported on a later commit
- **WHEN** the user runs `vt history --trend`
- **THEN** that revision lists the requirement as added and its total includes it, while earlier revisions do not

### Requirement: EVD-010 Detect unreliable checks

`vt history --flaky` SHALL group recorded attempts of active criteria by check, revision and execution context, flag a group with both passing and failing attempts as flaky once it has `quality.minimum_attempts` passing or failing attempts, list the evidence behind each flag, and report timeouts and execution errors separately, without executing checks or changing the database.

#### Scenario: EVD-010-01 Flag a mixed sequence with enough attempts

- **GIVEN** `quality.minimum_attempts = 3` and a check that passed, failed and passed on one commit in one context
- **WHEN** the user runs `vt history --flaky`
- **THEN** the check is `FLAKY` with two passes and one failure, and its three evidence IDs are listed in recording order

#### Scenario: EVD-010-02 Do not flag stable or undersampled checks

- **GIVEN** a check that passed three times and a mixed check with only two attempts
- **WHEN** the user runs `vt history --flaky`
- **THEN** the stable check is only counted as `CONSISTENT`, the mixed check is `UNCONFIRMED`, and a minimum below 2 is rejected

#### Scenario: EVD-010-03 Show execution errors separately

- **GIVEN** a check that timed out on every attempt
- **WHEN** the user runs `vt history --flaky`
- **THEN** the check is not flagged, has no outcome, and is listed under execution errors with its timeouts

#### Scenario: EVD-010-04 Split observations after a context change

- **GIVEN** a check that passed twice and then failed twice on the same commit after its execution environment changed
- **WHEN** the user runs `vt history --flaky --all`
- **THEN** the attempts form two consistent groups with different contexts, each reporting two contexts, and neither is flagged

#### Scenario: EVD-010-05 Read attempts only for listed checks

- **GIVEN** a long history where most groups are consistent and a few are flaky or have execution errors
- **WHEN** the user runs `vt history --flaky` without `--all`
- **THEN** every group is counted from aggregated outcomes, attempts are read only for the listed groups, and the listed checks, their order, counts and evidence IDs equal those of `--all` restricted to the listed groups

### Requirement: EVD-011 Preserve historical scope and comparable outcomes

VeriTrellis SHALL preserve historical evidence and distinguish missing context from comparable observations.

#### Scenario: EVD-011-01 Require decisive transitions

- **WHEN** adjacent revisions include a gap, partial coverage, timeout, error or skipped attempt
- **THEN** only transitions between verified and failed count as regressions or recoveries in the CLI, HTML and MCP

#### Scenario: EVD-011-02 Record empty scope

- **WHEN** all requirements are retired and later restored
- **THEN** the empty import has zero requirements and the trend shows removals and additions

#### Scenario: EVD-011-03 Export historical records after retirement

- **WHEN** a requirement or criterion is retired after verification
- **THEN** exporting its original revision preserves stable identifiers and evidence context through a signed round trip

#### Scenario: EVD-011-04 Enforce symmetric bundle limits

- **WHEN** an export exceeds 32 MiB per entry or 64 MiB per archive
- **THEN** it fails before publication and exact boundary sizes are allowed

#### Scenario: EVD-011-05 Exclude unknown contexts

- **WHEN** historical imported attempts lack a strict execution context
- **THEN** they remain accessible in history without contributing to flaky classifications

#### Scenario: EVD-011-06 Validate configured thresholds

- **WHEN** quality.minimum_attempts is supplied
- **THEN** only values from 2 through 1000 are accepted and omission defaults to 5

### Requirement: EVD-012 Preserve history relationships

The internal history model SHALL preserve project-scoped identities, original scope, selection, process observations, evidence and reviews independently of later scope membership.

#### Scenario: EVD-012-01 Restore a partial run

- **WHEN** a partial run with two selected cases and one observation is round-tripped
- **THEN** only the observed case has a result and its original evidence links survive

#### Scenario: EVD-012-02 Retain a retired criterion

- **WHEN** a later import omits a criterion and the history is restored
- **THEN** earlier evidence and reviews still refer to the original criterion version without restoring current membership

#### Scenario: EVD-012-03 Reject inconsistent links

- **WHEN** a restored graph references missing facts or attributes an observation outside its selected scope
- **THEN** validation fails without synthesizing records

#### Scenario: EVD-012-04 Reject ambiguous membership and selection

- **WHEN** a scope contains competing versions of a logical criterion or a run repeats an identical selection tuple
- **THEN** validation rejects the graph while allowing distinct criteria to select the same case

### Requirement: EVD-013 Identify individual history invocations

The internal history model SHALL assign a fresh project-scoped ID per invocation and preserve its scope, ordered selection, start, end, attempt number and completion independently of observed outcomes.

#### Scenario: EVD-013-01 Retry the same revision

- **WHEN** an invocation and two retries use the same scope and selection
- **THEN** all three identities survive even with identical timestamps and failed results do not imply interruption

#### Scenario: EVD-013-02 Replay an immutable run

- **WHEN** a terminal run is delivered again with the same project, ID and facts
- **THEN** the graph retains exactly one copy and rejects changed facts without overwriting it

#### Scenario: EVD-013-03 Reject invalid run metadata

- **WHEN** a run has the wrong project, missing identity, invalid attempt, invalid timing or inconsistent selection
- **THEN** admission fails without changing existing runs

### Requirement: EVD-014 Separate process and result facts

The internal graph SHALL count process duration once and attribute only observed cases to selected checks.

#### Scenario: EVD-014-01 Preserve mixed and missing cases

- **WHEN** a process reports a shared pass and a failure but omits another selected case
- **THEN** the shared case supports both selected criteria, the failure survives and the missing case has no evidence

#### Scenario: EVD-014-02 Reject inconsistent attribution

- **WHEN** a process has invalid timing or an evidence link names an incompatible case or mapping
- **THEN** validation rejects the graph

### Requirement: EVD-015 Preserve historical definitions

The model SHALL retain immutable requirement and criterion versions in project-local import snapshots.

#### Scenario: EVD-015-01 Restore a definition

- **WHEN** imports add, edit, retire and restore a criterion
- **THEN** prior memberships survive and identical restored versions are reused

#### Scenario: EVD-015-02 Distinguish missing scope and selection

- **WHEN** a caller queries a missing import, an explicit empty import or an unselected member
- **THEN** each is distinguishable and competing versions of one parent within a scope are rejected

### Requirement: EVD-016 Preserve verification context

The graph SHALL reuse immutable profiles, mappings and context versions while preserving matching rules.

#### Scenario: EVD-016-01 Revert a profile

- **WHEN** a profile changes and reverts
- **THEN** its original version is reused and prior evidence stays stale on a different revision

#### Scenario: EVD-016-02 Match the original context

- **WHEN** a consumer compares local, portable, strict or manual evidence
- **THEN** matching requires the corresponding fingerprint and compatible mapping and rejects unresolved references

### Requirement: EVD-017 Scope immutable history objects

The internal model SHALL identify immutable content by SHA-256 over a canonical project, type, schema version and payload while retaining separate observations.

#### Scenario: EVD-017-01 Preserve identity and isolation

- **WHEN** equivalent objects are retained or a restored scope is replayed in another order
- **THEN** reuse identical content and membership without sharing keys across projects, types or schemas

#### Scenario: EVD-017-02 Reject invalid objects

- **WHEN** a definition contains invalid UTF-8 or stored content differs from its identity
- **THEN** reject it without overwriting stored objects

### Requirement: EVD-018 Require history provider guarantees

The internal contract SHALL separate snapshot reads, atomic publication and optional synchronization and refuse missing mandatory guarantees before writing.

#### Scenario: EVD-018-01 Negotiate before mutation

- **WHEN** a provider is read-only or lacks a required security or atomicity capability
- **THEN** reject publication before invoking its writer

#### Scenario: EVD-018-02 Publish consistent snapshots

- **WHEN** a project publishes, retries or submits a conflicting run
- **THEN** readers observe complete isolated snapshots and failed writes preserve previous facts

### Requirement: EVD-019 Store normalized SQLite history locally

Local verification SHALL retain invocation and observed process facts in the configured SQLite database offline, together with the existing evidence projection.

#### Scenario: EVD-019-01 Read a durable snapshot

- **WHEN** a provider publishes a valid run, reopens and reads by project and run
- **THEN** it returns the same validated facts and rejects conflicting or cross-project access

#### Scenario: EVD-019-02 Record real commands atomically

- **WHEN** an approved verification records evidence
- **THEN** the corresponding normalized observations and evidence commit together or both roll back

#### Scenario: EVD-019-03 Respect storage boundaries

- **WHEN** a read is missing or exceeds supported bounds
- **THEN** the reader fails without writing or returning incomplete data

### Requirement: EVD-020 Preserve legacy evidence during SQLite upgrades

A write upgrade SHALL retain original evidence and manual decisions without inferring unavailable run boundaries, preserving compatibility with supported read-only schemas.

#### Scenario: EVD-020-01 Preserve existing facts

- **WHEN** a legacy database with recorded evidence, reviews and scan details upgrades
- **THEN** the original identifiers, timestamps, origins, scope, results and details remain accessible and unavailable run and process identifiers are null

#### Scenario: EVD-020-02 Recover an interrupted upgrade

- **WHEN** a write fails during migration
- **THEN** reopening retains the old schema and data, retry succeeds and unsupported newer schemas remain untouched

#### Scenario: EVD-020-03 Link only known observations

- **WHEN** migrating existing normalized runs or recording new local evidence
- **THEN** link only unambiguous observed cases and retain unrelated or imported records without guessed associations

### Requirement: EVD-021 Preserve attempts through bounded history compression

SQLite history SHALL retain independent invocation identities, durations and errors through versioned lossless fact encoding and bounded writes.

#### Scenario: EVD-021-01 Read repeated attempts selectively

- **WHEN** a caller reads one of one hundred repeated attempts
- **THEN** the selected attempt retains its duration and error without decoding unrelated runs

#### Scenario: EVD-021-02 Reject malformed blocks

- **WHEN** a selected block is truncated, oversized, inconsistent or unsupported
- **THEN** the read fails without partial results and valid legacy JSON remains readable

#### Scenario: EVD-021-03 Keep batches atomic

- **WHEN** a write fails after an earlier batch in the same publication
- **THEN** the transaction rolls back without committing a partial group

### Requirement: EVD-022 Report local history storage and synchronization limits

The CLI SHALL report a read-only project snapshot through `vt history status` and `vt history stats` in text and JSON, separating completion, synchronization, deduplication, compression and whole-database size.

#### Scenario: EVD-022-01 Inspect empty local storage

- **WHEN** both commands inspect a new local database
- **THEN** counts are zero and pending synchronization is unknown in text and null in JSON

#### Scenario: EVD-022-02 Measure repeated history

- **WHEN** multiple runs reference the same definitions
- **THEN** stats counts each attempt and reports separate bytes saved by reuse and compression along with logical, stored and whole-database bytes

#### Scenario: EVD-022-03 Distinguish partial runs from synchronization

- **WHEN** local runs include an incomplete invocation and remote synchronization is unavailable
- **THEN** both formats report partial runs separately and keep the number of pending records unknown

#### Scenario: EVD-022-04 Refuse unavailable or inconsistent storage

- **WHEN** stats encounters an unsupported schema or inconsistent size accounting
- **THEN** it fails without changing storage or printing misleading totals

### Requirement: EVD-023 Verify SQLite history parity and cost

The project SHALL check history decisions across SQLite upgrades and report storage costs against documented calibration targets.

#### Scenario: EVD-023-01 Compare trusted history decisions

- **WHEN** a legacy project with mixed attempts is upgraded
- **THEN** the same inputs return identical evidence, trends, flaky groups and gate decisions

#### Scenario: EVD-023-02 Measure history storage

- **WHEN** the history workload is exercised
- **THEN** the benchmark checks retained outcomes and reports storage and timing with explicit workload limits

#### Scenario: EVD-023-03 Preserve links on publication

- **WHEN** SQLite silently ignores insertion of a required evidence link for a new run
- **THEN** the group fails and leaves neither compatibility evidence nor a partial snapshot

### Requirement: EVD-024 Store large SQLite groups compactly

Local history SHALL avoid repeated graph rows for large single-group runs while preserving observed outcomes and atomic publication.

#### Scenario: EVD-024-01 Attribute batched evidence

- **WHEN** a verification group inserts multiple evidence records
- **THEN** each result receives its own correct identity and a short write rolls back the group

#### Scenario: EVD-024-02 Reconstruct compact snapshots

- **WHEN** two large runs reuse definitions
- **THEN** each snapshot preserves its own observations, process, selection and links and storage accounting distinguishes shared bytes

#### Scenario: EVD-024-03 Reject damaged compact records

- **WHEN** required observations or links are lost or modified
- **THEN** publication or reconstruction fails without exposing partial results

#### Scenario: EVD-024-04 Isolate incremental runs

- **WHEN** multiple processes publish separate groups against a large active scope
- **THEN** the committed partial run and the completed run retain distinct attempts even when sharing a catalog, and damaged definitions fail the read

### Requirement: EVD-025 Check compact evidence attribution

The SQLite provider SHALL reject disagreement between an observed compact snapshot and the original evidence identity or context.

#### Scenario: EVD-025-01 Detect reassigned observations

- **WHEN** a linked observation changes criterion, profile, plan or context
- **THEN** reconstruction fails without returning a partial snapshot

#### Scenario: EVD-025-02 Reject unreadable project identities

- **WHEN** a local project identifier exceeds the storage key limit
- **THEN** capture and diagnostics reject it before any snapshot can be committed

### Requirement: EVD-026 Read one requirement efficiently

The SQLite history reader SHALL use scoped evidence reads and preserve the chronological history of each requirement without materializing unrelated detail.

#### Scenario: EVD-026-01 Preserve attempts across storage layouts

- **WHEN** a user reads a requirement with automated and manual attempts
- **THEN** legacy and compact history retain identity, attribution, ordering and previous results, and unreadable scan or mutation summaries fail the read

### Requirement: EVD-027 Reject incomplete imports

Each nonduplicate import SHALL write exactly one row before being counted.

#### Scenario: EVD-027-01 Roll back a silently skipped insert

- **WHEN** SQLite silently ignores an automated or manual insert in a signed import
- **THEN** the import fails and no new record from the bundle remains

### Requirement: EVD-028 Validate sequential snapshots independently

The history reader SHALL retain integrity checks and independent results across a sequence of snapshot reads.

#### Scenario: EVD-028-01 Detect corruption after a valid snapshot

- **WHEN** a sequence includes a damaged snapshot following a valid one
- **THEN** the damaged snapshot never reaches the visitor and previous results remain independent

### Requirement: EVD-029 Preserve grouped evidence attribution

The storage engine SHALL preserve each evidence link and the existing commit boundary during grouped verification.

#### Scenario: EVD-029-01 Validate grouped records

- **WHEN** a grouped verification is persisted and reconstructed
- **THEN** each recorded case keeps its individual evidence and a mismatched result link is rejected

### Requirement: EVD-030 Validate compact observation positions

Sequential reads SHALL enforce the same observation invariants as independent full validation.

#### Scenario: EVD-030-01 Replay changed attempts

- **WHEN** a later attempt reuses a compact template
- **THEN** shared cases retain their result ownership and invalid or inconsistent observations are rejected

### Requirement: EVD-031 Bound snapshot payloads by stored byte length

Snapshot queries SHALL enforce payload limits in bytes before transferring values to the decoder.

#### Scenario: EVD-031-01 Reject oversized records

- **WHEN** a fact or shared definition exceeds the payload limit in bytes, including text with fewer characters than bytes
- **THEN** the reader rejects the record without returning its payload

### Requirement: EVD-032 Scope template reuse to one consistent read

A sequential reader SHALL reuse a verified definition only within its own isolated read transaction and validate every run independently.

#### Scenario: EVD-032-01 Detect corruption across visits

- **WHEN** a previously verified template changes between read transactions
- **THEN** the next visit rejects the damaged definition before delivering a snapshot

### Requirement: EVD-033 Distinguish history performance workloads

History measurements SHALL distinguish single-requirement history (target under 250 ms), interactive summaries of 100 runs (under 500 ms), and full validation of 100 snapshots containing 200,000 outcomes (under 3 seconds, ideally under 2 seconds) on a million-outcome fixture.

#### Scenario: EVD-033-01 Preserve complete replay

- **WHEN** a benchmark reports complete reconstruction
- **THEN** it checks every run and its evidence attribution, reports first and repeated timings separately and never substitutes a summary

### Requirement: EVD-034 Reject malformed snapshot records

Snapshot readers SHALL check every definition reference and require text fact identities.

#### Scenario: EVD-034-01 Reject malformed records

- **WHEN** a run contains an extra orphan definition reference or a binary fact kind or ID
- **THEN** independent and cached reads reject it without returning a partial snapshot

### Requirement: EVD-035 Preserve evidence identity across imports

Import SHALL reject a UID already assigned to the opposite evidence kind, including during dry runs.

#### Scenario: EVD-035-01 Reject cross-kind collisions atomically

- **WHEN** a signed bundle reuses a stored manual UID for automated evidence or vice versa
- **THEN** the complete import is rejected without adding any records

### Requirement: EVD-036 Preserve compact requirement history

The history command SHALL report identical entries for the same evidence in compact and legacy layouts.

#### Scenario: EVD-036-01 Compare compact retries

- **WHEN** a complete group with missing and shared observations is retried
- **THEN** its requirement history matches the equivalent legacy evidence including previous results

### Requirement: EVD-037 Reject conflicting evidence replays

Import and preview SHALL reject binary UID aliases and conflicting immutable evidence fields, including attribution and execution metadata.

#### Scenario: EVD-037-01 Reject changed records

- **WHEN** a signed record collides with a different stored review or automated attempt
- **THEN** reject the entire bundle without increasing the evidence count

### Requirement: EVD-038 Enforce committed import trust

Import SHALL compare the local project identity and trust policy with the configuration committed at HEAD.

#### Scenario: EVD-038-01 Reject local trust overrides

- **WHEN** a local edit changes a signer, matching mode or project identity
- **THEN** preview and import reject the policy without recording evidence

### Requirement: EVD-039 Preserve snapshot text

History publication SHALL reject malformed UTF-8 before JSON serialization can replace identity or decision bytes.

#### Scenario: EVD-039-01 Reject malformed provenance

- **WHEN** a revision, reviewer or decision contains invalid UTF-8
- **THEN** the provider writer is never called

### Requirement: EVD-040 Separate shared history permissions

Shared providers SHALL enforce explicit project roles, default agents to read-only access and never infer signing or official verification authority from storage grants.

#### Scenario: EVD-040-01 Independent grants

- **WHEN** a principal requests an operation outside its roles or project
- **THEN** deny it even for an administrator or an agent without explicit write approval

#### Scenario: EVD-040-02 Publication authorization

- **WHEN** a shared snapshot contains automated facts and manual decisions
- **THEN** require Publisher and Reviewer at commit or publish nothing

#### Scenario: EVD-040-03 Unsupported guarantees

- **WHEN** transport or required provider authorization is unavailable
- **THEN** reject the operation before accessing stored facts

### Requirement: EVD-041 Protect history credentials

Signing SHALL accept environment references without echoing credentials. Shared providers SHALL resolve protected references through native credential chains inside trusted adapters, prefer short-lived identities and keep credentials out of tracked files, argv and diagnostics.

#### Scenario: EVD-041-01 Restrict subprocess inheritance

- **WHEN** local Git settings are discovered with credentials and tracing in the parent environment
- **THEN** exclude credential and trace variables from the child

#### Scenario: EVD-041-02 Protect signing operations

- **WHEN** a signed export succeeds or credential lookup or parsing fails
- **THEN** exclude credential values from output, errors, history JSON, stored evidence and bundle entries

### Requirement: EVD-042 Authenticate history manifests

A signed history envelope SHALL bind its version, project, source and snapshot commits, run, attempt, CI origin, signer, scope, configuration, mappings, context, results and artifact digests.

#### Scenario: EVD-042-01 Authenticate the complete manifest

- **WHEN** a signed envelope differs from the independently expected manifest or uses an unknown signer or unsupported version
- **THEN** reject it before activation

#### Scenario: EVD-042-02 Preserve evidence bundles

- **WHEN** a version one evidence ZIP is previewed or imported
- **THEN** retain bundle interoperability and reject unknown signers without echoing their supplied key

### Requirement: EVD-043 Isolate official history

Shared history SHALL scope identity, reads, writes and deduplication by project. Official eligibility SHALL require current signer authority and matching context independently.

#### Scenario: EVD-043-01 Project boundaries

- **WHEN** another project uses the same run ID or identical artifact bytes
- **THEN** isolate its records and reject unauthorized reads and writes before lookup

#### Scenario: EVD-043-02 Official decisions

- **WHEN** evidence is local, untrusted, revoked, stale or mismatched
- **THEN** deny official eligibility in strict and portable modes

#### Scenario: EVD-043-03 Missing local approval

- **WHEN** neither a local record nor a plan supplies approval
- **THEN** report no match

### Requirement: EVD-044 Enforce signing key lifecycle

Official shared history SHALL require protected key authority and independent publication timing. Retirement SHALL preserve eligible earlier history and revocation SHALL quarantine all affected evidence without deleting audit history.

#### Scenario: EVD-044-01 Rotate signing authority

- **WHEN** a key is replaced or retired
- **THEN** require an explicit grant for the replacement and reject publication at or after retirement under the old key

#### Scenario: EVD-044-02 Reject backdating and quarantine

- **WHEN** trusted timing is unavailable, mismatched or invalid, or the key is revoked
- **THEN** exclude the evidence from official use while retaining the signed record and lifecycle events

### Requirement: EVD-045 Minimize shared history

Shared history SHALL allowlist fields, keep excluded data private, normalize artifact paths and require explicit artifact policy. Public summaries SHALL require independent approval.

#### Scenario: EVD-045-01 Private and public projections

- **WHEN** private results contain secrets, personal details or vulnerability findings
- **THEN** exclude them from shared records and expose only separately approved aggregate counts publicly

#### Scenario: EVD-045-02 Artifact approval

- **WHEN** an artifact is requested
- **THEN** require a safe normalized path and exact project, digest and size approval

#### Scenario: EVD-045-03 Private diagnostics

- **WHEN** a ZIP with unexpected metadata is rejected
- **THEN** omit untrusted names from diagnostics and close the archive

### Requirement: EVD-046 Diagnose and audit history security

The CLI SHALL distinguish observed, unknown and unsupported security controls. Shared providers SHALL record structured decisions without secrets and fail closed on mandatory audit failure.

#### Scenario: EVD-046-01 Security report

- **WHEN** an operator runs vt history doctor --security
- **THEN** report read-only observations separately from unknown and unsupported protections
- **AND** the usage message for vt history without arguments lists the security command

#### Scenario: EVD-046-02 Audit decisions

- **WHEN** access, publication, verification or administration is authorized or rejected
- **THEN** record a bounded structured event without credentials or raw error text and deny operations when mandatory recording fails

#### Scenario: EVD-046-03 Reject ambiguous runs

- **WHEN** a binary run key aliases a text run
- **THEN** fail diagnostics without returning misleading counts

### Requirement: EVD-047 Separate execution and atomic evidence recording

Batch execution SHALL reject checks outside the selected batch before launch. The recorder SHALL publish per-check evidence and history in one transaction without retrying commands.

#### Scenario: EVD-047-01 Validate selection before dispatch

- **WHEN** a caller supplies a plan outside the batch or changes its group
- **THEN** block the call before running a command or writing evidence

#### Scenario: EVD-047-02 Preserve evidence attribution

- **WHEN** grouped and isolated checks exercise the same selectors
- **THEN** preserve per-check evidence and status and roll back both projections on publication failure

### Requirement: EVD-048 Validate benchmark evidence before measuring reads

The history benchmark SHALL verify the deterministic automated and manual evidence fields across all seeded criteria before reporting timings.

#### Scenario: EVD-048-01 Detect fixture drift

- **WHEN** a seeded selector, exit code or timestamp changes outside the sampled CLI response
- **THEN** reject the fixture even if row counts and outcomes still match
