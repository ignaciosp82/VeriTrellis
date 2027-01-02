# VeriTrellis Design

This document records the product vision, architecture, release scope and the design of each capability. It includes planned capabilities and illustrative designs. When each capability ships is planned in [GitHub milestones](https://github.com/ignaciosp82/VeriTrellis/milestones); see the [roadmap](ROADMAP.md). The [current OpenSpec specifications](openspec/specs/) define the behavior VeriTrellis is expected to support today.

**Category**: Software engineering tool for AI-assisted development  
**Model**: Local-first, open source, modular, and extensible  
**First release target**: 0.1.0  
**Documentation language**: English for technical documentation, with Spanish as an option for user-facing reports.

## 1. Project Vision

### 1.1. Definition

VeriTrellis is an independent tool for verifying, auditing, and demonstrating that software developed by AI agents meets a project's specifications, functional requirements, acceptance criteria, and technical constraints.

Its primary purpose is to establish verifiable links between:

- The original project requirements
- Tasks assigned to development agents
- Changes to the code
- Tests that check each requirement
- Actual test results
- Evidence of compliance
- Potential regressions introduced during development

VeriTrellis provides quality control independently of the agents that implement the software. An agent's completion claim, plausible code, and the agent's own test results each require independent assessment. VeriTrellis examines the available evidence to determine which requirements are implemented, verified, failing, or still pending verification.

### 1.2. Problem

In multi-agent development, agents can produce working code for their individual tasks while the combined result falls short of the project's overall requirements.

Common problems include:

- Requirements that appear implemented but fail some acceptance criteria
- Insufficient tests or tests authored by the same agent that implemented the feature
- Implemented features without tests demonstrating their behavior
- Integration errors between components
- Regressions introduced by later changes
- Requirements overlooked during development
- Differences between the planned and implemented architecture
- Completion claims without sufficient evidence
- Missing traceability between requirements, tasks, code, and tests

VeriTrellis should answer one question reliably. **Can we demonstrate that the software meets its specification?**

### 1.3. Principles

1. **Evidence first.** A compliance claim requires evidence before it can count as verified.
2. **Independence.** Verification is independent of the agent developing the code.
3. **Determinism.** The same context and normalized results produce the same verdict. External tests may be nondeterministic.
4. **Traceability.** Requirements can be linked to their implementations and tests.
5. **Local-first.** Core operation works without external services.
6. **Provider independence.** Core operation works without Claude, OpenAI, Gemini, or any particular provider.
7. **Extensibility.** The architecture supports new test types and integrations.
8. **Transparency.** The tool explains why a requirement is verified, failed, or pending.
9. **Security.** Code execution and project changes require explicit controls.
10. **Interoperability.** VeriTrellis consumes documented specification formats and integrates with existing test tools.

## 2. Relationship to the Existing Ecosystem

VeriTrellis connects specification sources to project-owned tests and implementation links.

### 2.1. SpecTorque Integration

SpecTorque assesses specification quality and detects problems in requirements. VeriTrellis consumes those requirements and assesses compliance during and after development.

The adapter should:

- Import requirements and acceptance criteria.
- Preserve original identifiers.
- Identify requirements that lack associated tests.
- Link requirements to implementations.
- Evaluate compliance.
- Detect requirements that stop passing after later changes.

Specification quality analysis remains SpecTorque's responsibility. The VeriTrellis adapter consumes its documents and reports. Inspect the repository and documented interfaces before relying on an API. Use file-based import when a stable interface is unavailable.

### 2.2. Task Traceability

Project mappings connect requirements to task identifiers and implementation files. Use `vt requirement <id>` to inspect these links alongside tests and evidence. Task scheduling and agent coordination stay with the project's own tools.

### 2.3. Independence

VeriTrellis works independently of external specification tools. It supports:

- Projects with conventional Markdown specifications
- Projects without a prior planning system
- Projects developed by a single agent or multiple agents
- Projects developed by programmers without agents

### 2.4. Requirement Sources

The MVP should recognize requirements from Spec Kit, Spec Kitty, OpenSpec, Kiro, BMAD, ZeeSpec, SpecTorque output files, and generic Markdown. It should also accept VeriTrellis's native structured import format.

OpenSpec imports preserve [indented examples](https://github.com/ignaciosp82/VeriTrellis/issues/216) and [line boundaries](https://github.com/ignaciosp82/VeriTrellis/issues/217). [Empty named scenarios](https://github.com/ignaciosp82/VeriTrellis/issues/218) are omitted in documents with a Purpose section. Review retirements before applying an import. The importer follows the [actual depth of the Requirements section](https://github.com/ignaciosp82/VeriTrellis/issues/224) and stops at the next peer or shallower heading.

`vt scan` identifies the source and format when there is enough information and shows which files and requirements can be imported. `vt requirements import` previews the import and provides a way to apply it. Importers preserve existing identifiers and acceptance criteria, record the source, and leave the source files intact.

Document the formats and versions covered for each tool, using representative examples based on documented artifacts. If detection is ambiguous, users should be able to select an importer explicitly. Unsupported vendor Markdown can be treated as generic Markdown so users can review what is recoverable. Recognition and import work locally without installing the source tools.

## 3. Core Capabilities

### 3.1. Requirements Traceability Engine

The core engine maintains traceability between requirements, tasks, implementations, tests, and evidence. Each requirement should have a unique ID, name, description, acceptance criteria, priority, original source, related tasks and files, related tests, current status, and verification history.

Example:

<!-- veritrellis:ignore -->

REQ-001: User registration.

Description:

The system allows a user to register with an email address and password.

Acceptance criteria:

- AC-001: The user can register with a valid email address.
- AC-002: The system rejects duplicate email addresses.
- AC-003: The password must satisfy the security policy.
- AC-004: The system stores passwords securely.
- AC-005: The system returns an understandable error for invalid input.

Related tasks:

- TASK-001: Implement the registration endpoint.
- TASK-002: Implement input validation.
- TASK-003: Implement user persistence.

Implementation:

- src/auth/register.ts
- src/auth/validators.ts
- src/users/user.repository.ts

Tests:

- tests/auth/register.test.ts
- tests/auth/validation.test.ts
- tests/integration/users.test.ts

<!-- veritrellis:resume -->

The engine evaluates each criterion separately. A requirement with four satisfied criteria and one failed criterion cannot be fully verified.

### 3.2. Test Mapping Engine

Existing tests can be linked to requirements through explicit configuration, IDs in test names, framework markers or annotations, imported results from external tools, manual assignment, or AI-assisted suggestions subject to review.

The following YAML maps criteria to test selectors. The project references the file in `veritrellis.toml`.

```yaml
requirements:
  - id: REQ-001
    criteria:
      - id: AC-001
        tests:
          - tests/test_register.py::test_register_valid_email
      - id: AC-002
        tests:
          - tests/test_register.py::test_reject_duplicate_email
```

Requirement-level test links provide traceability. Verification of a criterion requires an explicit link at criterion level. Runner adapters decouple execution from the core so projects can use different languages and frameworks, including pytest, Jest, and others.

### 3.3. Independent Test Verification

The engine distinguishes implemented code, existing tests, executed tests, passing tests, and verified requirements. A link on its own does not verify a feature.

Verify that the test exists, can run, completes successfully, can be associated with the requirement, applies to the revision under analysis, and covers the associated acceptance criteria.

Where practical, support tests authored by a person or by an agent other than the implementer. Record test provenance and evaluate the tests on their merits.

### 3.4. Test Generation Assistant

An optional AI layer may propose tests from acceptance criteria. For a requirement that email addresses are unique, it could propose registration with a new address, an existing address, case differences, concurrent requests using the same address, or leading and trailing spaces.

The assistant should support human review, record which model made a proposal, and keep approval separate from generation. A proposed test must run before it can contribute evidence. The product works without the assistant. Use a provider interface so implementations can be replaced. The first iteration after the MVP may provide proposals for review.

### 3.5. Regression Detection Engine

To determine whether a later change broke previously working behavior:

1. Identify the Git revision to analyze.
2. Find modified files.
3. Estimate impact from links between files, requirements, and tests.
4. Select potentially affected tests and flag changes with unknown impact.
5. Run the relevant checks.
6. Compare the results with an earlier run.
7. Identify new failures and confirmed regressions.

Report new and pre-existing failures, tests that are no longer run, indeterminate outcomes, and affected requirements separately. An unchanged implementation file is insufficient to confirm that a requirement remains verified. Provide a way to run the full suite when needed.

### 3.6. Evidence Management

Every verification should produce structured evidence containing an ID, requirement, acceptance criterion, verification type, test or command or manual-review description, Git revision, timestamp, process exit code where applicable, outcome, duration, relevant logs, artifact paths, environment information, and initiating agent or user when known.

Keep evidence history so users can track compliance over time. Each record remains tied to the revision it describes. Current evidence depends on the commit, criterion version, applicable mapping, verification profile, and environment. The MVP requires a clean Git worktree to record evidence against a commit. Evidence that is no longer current remains in history.

### 3.7. Requirement Status Engine

The proposed aggregate states are:

- `NOT_IMPLEMENTED`. No implementation has been identified.
- `IMPLEMENTED_UNVERIFIED`. An implementation exists and evidence is insufficient.
- `PARTIALLY_VERIFIED`. Some criteria are verified and others remain pending.
- `VERIFIED`. All criteria have satisfactory current evidence, including required manual reviews, with no known blocking issues.
- `FAILED`. At least one current check has failed.
- `BLOCKED`. A dependency or impediment prevents verification.
- `NEEDS_REVIEW`. Available information is insufficient or a human decision is required.

Calculate states deterministically. `VERIFIED` requires criteria and current evidence. Each automated criterion needs at least one explicitly linked test. Each manual criterion needs a recorded review. A missing or stale result, or a result from another commit, leaves the current check unverified. Manual criteria count toward compliance and remain pending until a current review is recorded.

Apply precedence in this order. A current failure takes precedence, followed by an active blocker, then full verification, partial verification, and the need for review. Otherwise, use `IMPLEMENTED_UNVERIFIED` or `NOT_IMPLEMENTED` based on the identified implementation. A skipped, missing, or indeterminate test leaves its check pending. Reports show individual outcomes when an aggregate state prioritizes a failure or blocker.

### 3.8. Compliance Dashboard

Summarize total, implemented, verified, partially verified, failed, and pending requirements. Show covered criteria, executed tests, failed tests, tests without requirement or criterion links, and the latest analyzed revision and verification run.

For example, Booking Platform might show 40 requirements, including 25 verified, 6 partially verified, 3 failed, 4 unimplemented, and 2 blocked or pending.

Test coverage is the number of automatable criteria with at least one linked test divided by all automatable criteria. Execution success is reported by test result. Compliance includes all criteria, including manual ones, and reports counts by state. A zero denominator makes the metric inapplicable. Show these measures separately so readers can distinguish coverage, execution success, and compliance.

## 4. Technical Architecture

### 4.1. Approach

Build a modular, local-first, extensible architecture. Keep the core logic independent of the UI, CLI, MCP, AI providers, CI/CD systems, and testing frameworks. Each interface should be able to use the same engine.

### 4.2. Technology

- Go for the core, CLI, and MCP server, with one module and a supported version pinned in `go.mod`.
- Go structs and interfaces for models and contracts, with explicit validation of configuration, imports, and CLI and MCP inputs.
- SQLite for local storage through `database/sql` and a CGO-free driver such as `modernc.org/sqlite`.
- `go test` and the standard `testing` package for internal tests.
- Git for revision identity, TOML for configuration, and YAML and JSON for interchange.
- The official Go MCP SDK (`github.com/modelcontextprotocol/go-sdk`) for agent integration.

`vt` verifies projects independently of their language and framework. Runners execute external checks in the project environment and normalize results. The MVP includes a pytest adapter and generic profiles for other frameworks, build commands, and artifact checks. A JUnit XML adapter (Section 13.16) gives case-level results for most other test frameworks.

### 4.3. Proposed Directory Layout

```text
veritrellis/
├── cmd/vt/main.go
├── internal/
│   ├── app/            # Services shared by CLI and MCP
│   ├── core/           # Requirements, traceability, status, and evidence
│   ├── discovery/
│   ├── runners/        # pytest and generic commands
│   ├── regression/
│   ├── integrations/
│   ├── storage/
│   │   └── migrations/
│   ├── reports/
│   ├── security/
│   ├── cli/
│   └── mcp/            # Agent integration
├── tests/
│   ├── integration/
│   ├── testdata/
│   └── e2e/
├── examples/
├── docs/
├── openspec/
│   ├── specs/          # Current specifications by capability
│   └── changes/        # Active proposals and archived changes
├── go.mod
├── go.sum
├── README.md
├── LICENSE
└── CHANGELOG.md
```

Unit tests live alongside the code in `*_test.go` files. The layout can evolve while preserving the separation of responsibilities.

### 4.4. Distribution and Installation

Starting with 0.1.0, publish a `vt` executable (`vt.exe` on Windows) for each supported Windows, macOS, and Linux architecture, built with `CGO_ENABLED=0`. Publish SHA-256 checksums and document the supported targets. Users download the appropriate executable and add it to their `PATH` or configure its path in the MCP client.

The executable runs without an installation of Go, Python, Node.js, or a SQLite server. Revision-bound checks still require Git. Each project provides the tools required by its verification profiles. Docker is needed for profiles that require Docker isolation.

## 5. Data Model

The proposed data model connects entities independently of any planning system.

### 5.1. Project

Represents a software project.

- `id`
- `name`
- `root_path`
- `created_at`
- `updated_at`
- `active_revision`
- `configuration`

### 5.2. Requirement

Represents a functional or nonfunctional requirement.

- `id`
- `project_id`
- `external_id`
- `title`
- `description`
- `requirement_type`
- `priority`
- `source`
- `source_reference`
- `created_at`
- `updated_at`

The status engine evaluates the state from the evidence in the requested context. `external_id` preserves the original identifier from SpecTorque or another source. The internal ID stays stable when the same source is reimported. Conflicts between sources are shown before an import is applied. Criterion IDs are scoped to their requirement.

### 5.3. AcceptanceCriterion

Represents a verifiable condition within a requirement.

- `id`
- `requirement_id`
- `external_id`
- `description`
- `verification_type`
- `expected_result`
- `priority`
- `manual_review_required`

### 5.4. Task

Represents a development task identified by the project.

- `id`
- `external_id`
- `title`
- `description`
- `source`
- `assigned_agent`
- `status`
- `created_at`
- `updated_at`

### 5.5. Implementation

Represents a link between requirements and elements of the code. Compliance still requires evidence.

- `id`
- `requirement_id`
- `task_id`
- `file_path`
- `symbol_name`
- `git_revision`
- `confidence`
- `source`

### 5.6. Test

Represents a test.

- `id`
- `name`
- `framework`
- `file_path`
- `test_identifier`
- `test_type`
- `source`
- `created_at`

### 5.7. TestRequirementMapping

Links a test to a requirement or acceptance criterion.

- `test_id`
- `requirement_id`
- `acceptance_criterion_id`
- `mapping_source`
- `confidence`
- `reviewed`

### 5.8. VerificationRun

Represents a verification run.

- `id`
- `project_id`
- `git_revision`
- `base_revision`
- `verification_context_fingerprint`
- `execution_mode`
- `started_at`
- `finished_at`
- `overall_result`
- `environment`
- `initiated_by`

### 5.9. Evidence

Represents a record captured during a verification.

- `id`
- `verification_run_id`
- `requirement_id`
- `acceptance_criterion_id`
- `test_id`
- `result`
- `exit_code`
- `duration`
- `command`
- `output_reference`
- `created_at`
- `environment_fingerprint`
- `criterion_version`
- `mapping_fingerprint`
- `author` for manual reviews

### 5.10. Agent

Represents an external agent identified during the process.

- `id`
- `name`
- `provider`
- `session_reference`
- `external_identifier`

VeriTrellis records agent activity when integrated systems provide it. Agent management remains with those external systems.

## 6. Project Configuration

The project uses `veritrellis.toml` as its main configuration file. Imported documents and mappings are data. Configure execution profiles through a trusted local source and record approval outside the imported files.

The following example illustrates the configuration design. The [architecture guide](docs/architecture.md) describes the configuration supported by the current implementation.

```toml
[project]
name = "booking-platform"
root = "."

[paths]
specifications = ["specs/**/*.md"]
tests = ["tests/**/*", "e2e/**/*"]
mappings = ["specs/test-mappings.yaml"]

[storage]
database = ".veritrellis/state.db"

[git]
base_revision = "main" # Set an existing reference in the project.

[verification]
default_timeout = 120
allow_parallel_tests = false

[reporting]
formats = ["markdown", "json"]

[security]
execution_mode = "restricted"
allow_network = false

[integrations.spectorque]
enabled = false
path = "."
```

Validate the actual configuration during initialization. The MVP supports initialization, import, and requirement queries without Git. Recording current evidence and comparing revisions require Git. Adjust settings to suit the project.

## 7. Verification System

### 7.1. Verification Types

| Type | Purpose |
| --- | --- |
| `STATIC` | Linters, type checking, static analysis, structural checks, and project rules |
| `UNIT` | Unit tests |
| `INTEGRATION` | Integration tests between components |
| `API` | Endpoint and API contract tests |
| `E2E` | End-to-end behavior checks |
| `SECURITY` | Automated security checks |
| `CONTRACT` | Contract checks between services or components |
| `MANUAL` | Verification that requires human review |

Types describe the purpose of a check. In the MVP, pytest and authorized project commands cover automated checks, and the CLI records manual reviews. JUnit XML reports (Section 13.16) cover case-level results from most other frameworks. Add specialized adapters only where they give something JUnit XML cannot, such as discovery without execution or extra result data.

### 7.2. Common Runner Interface

All runners should implement a common interface. The proposed contract is:

```go
type VerificationRunner interface {
    Discover(project Project) ([]Verification, error)
    Validate(verification Verification) error
    Execute(ctx context.Context, verification Verification, execution ExecutionContext) (RawResult, error)
    ParseResult(raw RawResult) ([]VerificationResult, error)
}
```

`Discover` inspects files and configuration without executing project code. `Execute` respects the authorized profile, cancellation, timeout, and isolation policy. `ParseResult` normalizes evidence at the level of detail the runner can provide. Typed models and clear contracts keep project logic independent of individual frameworks.

### 7.3. Normalized Results

All runners use a common set of outcomes:

- `PASSED`
- `FAILED`
- `SKIPPED`
- `ERROR`
- `TIMEOUT`
- `BLOCKED`
- `UNKNOWN`

Keep the normalized outcome and relevant original framework data, applying secret-handling rules and log limits. Generic commands provide evidence only for the criteria declared for their profile. Verifying individual test cases requires those cases to be identified in the results.

## 8. Impact Analysis and Regressions

When code changes, VeriTrellis should identify requirements and tests that may be affected. For example, an agent modifies:

```text
src/auth/register.ts
```

The tool follows existing links to these requirements:

<!-- veritrellis:ignore -->

- REQ-001: User registration.
- REQ-004: Email validation.
- REQ-007: Password recovery.

<!-- veritrellis:resume -->

The associated test files are:

```text
tests/auth/register.test.ts
tests/auth/validation.test.ts
tests/auth/recovery.test.ts
```

The design distinguishes potential impact from explicit links, inferred impact from proximity or dependencies in future iterations, and unknown impact. An unchanged directly linked file cannot establish that a requirement is unaffected.

The MVP uses explicit links for `vt verify --changed` and reports unknown impact. The roadmap also calls for `vt verify --all` to run the full suite. Confirm a regression only by comparing a passing baseline with a later failure in a comparable run. Report skipped tests, missing tests, and indeterminate results separately. Dependency graphs may extend the analysis later.

## 9. Command-Line Interface

`vt` is the primary interface for the first release. This section describes the CLI design, including planned command forms. See [current OpenSpec specifications](openspec/specs/) for implemented behavior.

### 9.1. Initialization

```bash
vt init
```

Initialize VeriTrellis in the current project. Detect the project type, Git, specification documents, and signs of common testing frameworks in configuration and declared dependencies. Create project configuration and local storage, and show what was detected. Application files remain intact.

### 9.2. Discovery

```bash
vt scan
```

Identify specifications, recognized formats and sources, importable requirements, ambiguous inputs, test files and configured selectors that can be detected without invoking a framework, project structure, available integrations, and known explicit links. Report relationships only when discovery can justify them.

### 9.3. Requirement Import

```bash
vt requirements import
```

Preview what can be imported from configured sources, including duplicates and identifier conflicts, before applying the import.

### 9.4. Project Status

```bash
vt status
vt status --format json
```

Show the verification status of the project.

### 9.5. Verification

The design calls for selected checks and full-suite verification. The following examples include proposed shorthand and selector combinations:

```bash
vt verify
vt verify --requirement REQ-001
vt verify --changed
vt verify --all
vt verify --dry-run
```

In this design, `vt verify` without a selector would run all configured checks, like `--all`. The proposed selectors `--requirement`, `--changed`, and `--all` are mutually exclusive and can be previewed with `--dry-run`. A preview shows the plan without launching project commands or writing evidence or state. For current selector, profile, and approval syntax, see the [safe execution specification](openspec/specs/safe-execution/spec.md).

### 9.6. Reporting

```bash
vt report
vt report --format markdown
vt report --format json
vt report --format html
```

Generate a complete report. The HTML export is a standalone document that uses
the same data model as Markdown and JSON.

### 9.7. Requirement Details

```bash
vt requirement REQ-001
```

The proposed detail view covers the description, acceptance criteria, associated tasks, linked implementations and tests, evidence, current status, and history.

### 9.8. Revision Comparison

```bash
vt diff
```

Compare the current Git revision against the configured base. Use `--base <rev>` to choose another base. If the base is unavailable, report the reason. Distinguish estimated impact from regressions confirmed by comparable runs.

### 9.9. Manual Review

`vt evidence add-manual` records an authorized review with a requirement, criterion, author, outcome, and description. VeriTrellis associates it with the current context and preserves its date and history.

### 9.10. MCP Server

```bash
vt mcp serve --project <path>
```

Expose the project's verification data to a local MCP client. See the integration design in Section 10.

## 10. MCP Integration

Agent integration uses one shared skill in the open Agent Skills format. `vt integrate` installs it in `.agents/skills`, read by Codex, OpenCode, GitHub Copilot, Cursor, Gemini CLI and most other agents, and `--agent` adds directories such as `.claude/skills` (Claude Code, ThinkRail) or `.kiro/skills`. A short `SKILL.md` covers the daily workflow (mapping tests to criteria, approved verification, change impact, failure investigation) and `references/` holds setup, runner, release and MCP details. A manifest of file hashes lets later releases update unedited copies and preserve local edits, and `vt integrate --check` reports stale copies. `scripts/check_cli_docs.py` fails when the skill omits a command or shows a flag that does not exist. All agents use the same `vt` executable from the project root.

The client starts `vt mcp serve --project <path>` over MCP `stdio`. Standard output carries the protocol, and diagnostics go to standard error. See the [architecture guide](docs/architecture.md#local-mcp-server) for Codex and OpenCode setup. Compatible agents, including Claude Code and Codex, should be able to query verification without direct database access.

The initial MCP release exposes the read-only queries in Sections 10.1 through 10.6, 10.9 and 10.11. It exposes historical Docker evidence, while `vt status` checks whether that evidence is current. A project can also let agents request verification runs (Section 10.7), propose test links (Section 10.8) and draft manual reviews (Section 10.10) for a person to decide.

### 10.1. get_project_status

Returns the project's overall verification status. With `summary`, it returns counts and requirement states without criteria.

### 10.2. list_requirements

Lists requirements with an optional status filter, in pages with an opaque cursor bound to the revision.

### 10.3. get_requirement_details

Returns the requirement, its acceptance criteria, and associated evidence.

### 10.4. list_failed_verifications

Returns failed checks.

### 10.5. get_requirement_coverage

Shows which requirements have test coverage and which criteria are pending.

### 10.6. get_affected_requirements

Takes a list of modified files and returns potentially affected requirements.

### 10.7. preview_verification, request_verification and get_request

Verification preview and request creation require `mcp.allow_verification_requests = true`. The server never runs checks. [#204](https://github.com/ignaciosp82/VeriTrellis/issues/204) scopes `get_request` to the intersection of startup and current grants for the stored kind. CLI approvals bind the resolved workspace, database, reviewed request and action. Check HEAD before claiming and compare the pending record inside the write transaction. Git and SQLite do not share an atomic transaction.

### 10.8. propose_mapping

Records a proposal to link existing tests to a criterion, with a reason. It appears only with `mcp.allow_mapping_proposals = true`. A person reviews the diff of the mapping file and applies it with `vt requests`.

### 10.9. get_latest_evidence

Returns the most recent records for a requirement.

### 10.10. propose_manual_evidence

Records the draft of a manual review with its result and description. It appears only with `mcp.allow_manual_evidence_proposals = true`. It becomes evidence when a person confirms it under their name with `vt requests`.

### 10.11. get_verification_trend

Returns the verification trend of Section 13.6 along recent first-parent revisions, the same JSON as `vt history --trend`, with an optional limit of 1 to 100 revisions. With `summary` it keeps each revision's counts, gaps, scope changes, regressions and recoveries and leaves out the per-requirement states and evidence IDs.

### 10.12. get_flaky_checks

Returns the test quality analysis of Section 13.13, the same JSON as `vt history --flaky`: counts per status for every group of comparable attempts and the flaky, unconfirmed and errored checks with their evidence IDs.

Document MCP tools with strict schemas, input validation, and structured responses. Queries are read-only by default. Tools that execute code or modify information require explicit controls.

## 11. Security and Execution

The initial release must include security controls. VeriTrellis handles third-party code and can execute project commands, so it uses a restrictive execution policy.

1. Treat commands found in Markdown and imported documents as data.
2. Require authorization for an agent's command recommendation before execution.
3. Maintain an explicit list of authorized commands and profiles.
4. Request approval before running unauthorized commands.
5. Apply time limits.
6. Support runtime resource limits.
7. Record commands that were executed.
8. Keep sensitive environment variables private.
9. Keep secrets out of logs and reports.
10. Require explicit permission before plugins can modify code.
11. Require authorization for access outside the project.
12. Use Docker isolation where available and configured.
13. Disable network access during tests that require no network.
14. Establish that tests can run together safely before enabling parallel execution.

Start with locally approved profiles specifying arguments, working directory, limits, and permissions. The isolation environment enforces network and resource restrictions. If it cannot enforce a control required by a profile, the run is `BLOCKED`. Trusted code can run locally without isolation with explicit authorization. Discovery and preview leave project commands unexecuted.

## 12. Reports and User Experience

Reports should be readable by developers and project leads. Markdown and JSON use the same normalized data. The Markdown design includes an executive summary, Git revision, requirement counts and states, acceptance criteria coverage, executed and failed tests, requirements with missing or partial verification, regressions, blocking issues, available evidence, and suggested actions.

Illustrative output:

```text
VERITRELLIS
Project: booking-platform

Revision: a81f3d2

Requirements: 40

VERIFIED:               25
PARTIALLY_VERIFIED:      6
FAILED:                   3
NOT_IMPLEMENTED:          4
BLOCKED / REVIEW:         2

Tests:
PASSED:                  124
FAILED:                    7
SKIPPED:                   3

Acceptance criteria:
TOTAL:                   110
VERIFIED:                 78
FAILED:                    9
PENDING:                  23

Critical findings:

[FAILED] REQ-001
Duplicate email registration is possible.

[FAILED] REQ-014
Payment endpoint does not reject unauthorized requests.

[REVIEW] REQ-023
No automated evidence available.
```

Link to or cite original logs and evidence when possible. A web interface can follow delivery of the core engine.

## 13. Capabilities

The [current specifications](openspec/specs/) define shipped behavior. Each increment below proposes a first implementation and a way to verify it. Command and configuration examples illustrate the intended interface. Consult the [README](README.md) for supported usage. Each capability links the issues that track its pending work; the [roadmap](ROADMAP.md) explains how they are scheduled.

### 13.1. Mutation Testing

Measure whether linked tests detect changes to behavior. The [HTTP pilot](examples/http-contract/#mutation-pilot) classifies three controlled mutations, and the [StrykerJS example](examples/mutation-report/) reads a real report.

**Implemented behavior.** A `mutation-json` profile runs the project's mutation tool and reads the report it writes in the mutation testing report schema. The run is approved and bound to the revision like any check, so there is no separate file to import and no stale report to credit. vt keeps the tool version, every count, and the location and covering tests of the mutants that were not killed, up to 100. The score is killed divided by killed plus survived. An empty denominator is unknown and gives `ERROR`, as does a run with pending mutants or runtime errors.

**Example.** `result_format = "mutation-json"` with `mutation.minimum_score = 80`. See [Mutation reports](docs/configuration.md#mutation-reports).

**Dependencies.** A versioned report fixture and explicit test mappings.

**Acceptance and verification.** Compare killed, survived, uncovered and execution-error fixtures against the source report. Show each count separately and flag incomplete runs even when all scored mutants were killed.

**Outside this increment.** Generating mutations in the core or guessing links to requirements.

**Tracking.** [#49](https://github.com/ignaciosp82/VeriTrellis/issues/49), [#50](https://github.com/ignaciosp82/VeriTrellis/issues/50)

### 13.2. Security Testing

Check locked dependencies against project policy. The `osv-scanner` result format reads [OSV-Scanner](https://github.com/google/osv-scanner) output natively, and the [dependency scan pilot](examples/dependency-scan/) runs a pinned scanner offline against committed npm lockfiles and a versioned OSV advisory fixture under [SEC-001 and SEC-003](openspec/specs/dependency-security/). Self-verification also checks VeriTrellis's own Go module with a pinned [govulncheck](examples/go-vulncheck/) under SEC-002 (offline fixtures) and SEC-005 (native live scan).

**Implemented behavior.** vt validates the scanner's exit code and JSON report before applying `security.minimum_severity` (default `low`). It rejects incoherent results as `ERROR`, such as findings without a failing exit code, an unscanned lockfile or a finding without a GitHub severity. The evidence keeps package, installed version, advisory and severity of every finding, or the reason the scan could not be judged (schema version 9), and reports and evidence bundles carry it. See [OSV-Scanner reports](docs/configuration.md#osv-scanner-reports).

For Go, the native `govulncheck` profile reports whether a vulnerable function is called. Validate its JSON stream, the pinned version and the database it actually read, since it scans an empty database as clean. A called vulnerability fails; a vulnerable module that is only required or imported is reported without failing.

**Example.** With `minimum_severity = "high"`, a `high` finding for `lodash 4.17.20` (`GHSA-35jh-r3h4-6jhm`) fails the policy. So does a call to `jws.Verify` from `golang.org/x/oauth2 v0.26.0` (`GO-2025-3488`).

**Dependencies.** An approved execution profile, committed lockfile, pinned scanner version and deterministic advisory fixtures.

**Acceptance and verification.** CI runs the pilot through vt without policy scripts and expects PASSED for compliance, FAILED for a policy violation, ERROR for a scanner without its advisory database and TIMEOUT for an expired attempt. Recorded scanner output covers thresholds and incoherent reports in self-verification. Self-verification also scans VeriTrellis's own module and fixture modules for a fixed, a called and an uncalled vulnerable dependency.

**Outside this increment.** A native govulncheck result format, other scanners and ecosystems, severities derived from CVSS, secret scanning, static analysis and configuration checks.

**Tracking.** [#45](https://github.com/ignaciosp82/VeriTrellis/issues/45), [#46](https://github.com/ignaciosp82/VeriTrellis/issues/46), [#61](https://github.com/ignaciosp82/VeriTrellis/issues/61)

### 13.3. Contract Testing

Detect API incompatibilities. The [HTTP pilot](examples/http-contract/) checks an OpenAPI response and detects a missing required field.

**Proposed approach.** Map an existing validator in a second service to an imported criterion. Record the operation, contract revision and validator outcome.

**Example.** `contract.operation = "GET /health"`

**Dependencies.** A pinned validator, a service fixture and revision comparisons.

**Acceptance and verification.** Run a compatible response, remove a required field, then restore it. Confirm regression and recovery in CI. An unavailable service must yield an inconclusive check.

**Outside this increment.** Consumer-driven contracts, schema compatibility across releases, AsyncAPI and GraphQL are later candidates.

**Tracking.** [#51](https://github.com/ignaciosp82/VeriTrellis/issues/51), [#62](https://github.com/ignaciosp82/VeriTrellis/issues/62)

### 13.4. AI-Assisted Verification

Help reviewers find tests for uncovered criteria.

**Implemented behavior.** [`vt suggest`](docs/cli/suggest.md) ranks tests from a local inventory (profile selectors, Go tests and pytest functions) for each criterion without tests. The deterministic `local` provider weighs shared words by rarity, prefers names over sources and explains each candidate. `--selector` shows the diff of the mapping file with an approval digest. Accepting writes that diff, dismissing hides the candidate until the criterion changes, and both decisions are recorded with the agent requests of Section 13.9. A decision is never evidence: only a separate approved run is.

**Providers.** `suggestions.provider = "local"` is the default and the only value, and any other value is blocked. A remote provider would need explicit consent before it sends project data. Agents that read the code can already propose links through `propose_mapping` (Section 10.8).

**Outside this increment.** Remote providers, automatic test approval, autonomous execution and mandatory hosted services.

**Tracking.** [#54](https://github.com/ignaciosp82/VeriTrellis/issues/54)

### 13.5. Continuous Verification

Adopt vt in an existing build. The [JavaScript templates](examples/downstream-js/) demonstrated regression and recovery on GitHub Actions and a local GitLab CE instance. They evaluate the committed `release.toml` with `vt gate`, generate `vt badges` for the same revisions, keep both with the reports and pass only when the gate passes. Pushes compare with the first parent so the regression rule has a base.

**Local replay.** [#277](https://github.com/ignaciosp82/VeriTrellis/issues/277) exercises CI-010-01 in a disposable clone of the consumer's committed HEAD. The [local helper](examples/downstream-js/README.md#replay-a-committed-change-locally) preserves the caller's checkout and database across repeated runs. [#279](https://github.com/ignaciosp82/VeriTrellis/issues/279) requires a completed run with matching report inputs before showing a local decision. [#281](https://github.com/ignaciosp82/VeriTrellis/issues/281) reserves a separate directory for each local replay using exclusive directory creation. Concurrent runs only retry a conflicting directory number, never a verification command. The provider templates retain the exact inputs used for their recorded receipts.

**Proposed approach.** Run alongside existing jobs, resolve the comparison base and retain reports on failure. Use incremental checks on pull requests and full checks on releases.

**Example.** `vt report --base <revision> --format html`

**Dependencies.** CI access to revision history and baseline evidence. Blocking policies depend on Section 13.10.

**Acceptance and verification.** Exercise a passing change, regression, recovery and missing baseline in a downstream pipeline. Inspect the archived report after each run and confirm the original test job still reports its own outcome.

**Outside this increment.** Replacing the project build or treating missing history as a confirmed regression.

**Tracking.** [#48](https://github.com/ignaciosp82/VeriTrellis/issues/48)

### 13.6. Verification History

Track changes over several revisions. [`vt history --trend`](docs/cli/history.md#trend-across-revisions) summarizes verification along recent commits, alongside the per-requirement history and the two-revision comparison of `vt diff`.

**Implemented behavior.** The trend walks the first-parent ancestry of HEAD, oldest first. Each revision shows verified requirements over the total in scope, failed, partially verified and without evidence. Scope comes from the import snapshot of the revision or the previous one on the path. Additions and removals are listed separately. The latest attempt of each check decides, and JSON output links each state to its evidence IDs. Revisions without evidence are gaps, and regressions and recoveries are reported only between adjacent revisions with evidence. The trend uses the outcome recorded at each revision, including imported evidence from Section 13.12. `vt report --format html --trend <n>` charts the same values in the dashboard and the full report, shading gaps instead of interpolating them.

**Example.** `vt history --trend --limit 10`

**Dependencies.** Stable requirement identifiers and recorded runs. Cross-machine trends depend on Section 13.12.

**Acceptance and verification.** Replay pass, failure and recovery across three revisions. Expect one regression and one recovery. Repeat with missing evidence in the middle and show a gap. Repeated attempts must not inflate revision counts.

**Outside this increment.** Inferring outcomes across gaps, deleting historical runs automatically and non-first-parent paths. The `get_verification_trend` MCP tool (Section 10.11) returns the JSON trend for up to 100 revisions, optionally as a summary without per-requirement lists.

**Tracking.** [#43](https://github.com/ignaciosp82/VeriTrellis/issues/43), [#44](https://github.com/ignaciosp82/VeriTrellis/issues/44), [#59](https://github.com/ignaciosp82/VeriTrellis/issues/59)

### 13.7. Verification Badges

Publish verification results in project READMEs. `vt badges` renders SVG, Shields-compatible JSON and Markdown. After each successful verification of main, CI publishes the badge JSON and the HTML report to GitHub Pages, and the repository README reads them through Shields.io. A failed run publishes nothing and the previous snapshot stays online.

**Proposed approach.** Render SVG and Shields-compatible JSON from the report model. Generate Markdown links to the revision report. Show status, verified requirements divided by all in scope, and regressions against a supplied base.

**Example.** `vt badges --base <revision> --format svg --output badges`

**Security indicator.** A `security` badge summarizes the current `osv-scanner` and `govulncheck` evidence ([13.2](#132-security-testing)) per lockfile and Go module: green `compliant` when every target with a scanner profile has a current complete scan without violations, red with the number of violating findings, grey `incomplete` while a target lacks a current complete scan and `unavailable` without scanner profiles. The JSON report exposes the counts as `summary.dependency_scans`.

**Mutation indicator.** A `mutation` badge shows killed / (killed + survived) over the current `mutation-json` evidence ([13.1](#131-mutation-testing)): green when every mutated target meets the minimum score, red with the score when one does not, grey `incomplete` while a target lacks a current complete report and `unavailable` without mutation profiles. The JSON report exposes the counts as `summary.mutation_scores`.

**Dependencies.** Revision reports and a CI publication location.

**Acceptance and verification.** Compare labels with JSON reports for pass, regression and recovery. Use green for success, red for confirmed failure and grey for unknown. Show unavailable for an empty denominator or absent comparison. Check links and escape SVG text.

**Outside this increment.** Hosting a badge service or embedding private evidence in public assets.

**Tracking.** [#47](https://github.com/ignaciosp82/VeriTrellis/issues/47), [#50](https://github.com/ignaciosp82/VeriTrellis/issues/50)

### 13.8. Advanced Impact Analysis

Identify indirect effects of a change. With [`impact.graph`](docs/configuration.md#dependency-graph), `vt diff`, `vt verify --changed`, `vt report` and the MCP tool `get_affected_requirements` also find criteria reached through dependencies, not only explicit links.

The [impact index](https://github.com/ignaciosp82/VeriTrellis/issues/226) groups patterns by their longest literal directory prefix. A lookup checks the full path, its ancestors and patterns without a literal prefix. The [mapping index](https://github.com/ignaciosp82/VeriTrellis/issues/227) retains source order within each document so duplicate links, provenance and diagnostics remain consistent.

**Implemented behavior.** vt reads a project-supplied JSON graph of modules, their paths and the modules they depend on, from Git at the base and head revisions, and merges both. Changed files are traced through reverse dependencies; cycles are visited once. Each criterion whose linked files are reached becomes an inferred candidate, listed once with the shortest path and the changed file it comes from, separately from explicit links. `vt verify --changed` selects explicit and inferred checks in one approved batch, reports the subset against all runnable checks, and `--explicit-only` skips inferred checks. Changed files outside the graph, or whose dependents have no links, stay in unknown impact with a reason. Without a graph nothing changes.

**Example.** `impact.graph = "dependencies.json"`

**Dependencies.** A versioned graph, Git changes and traceability mappings.

**Acceptance and verification.** Change a shared dependency in a fixture with a cycle. List each affected criterion once, explain the path and flag missing graph data as unknown. Compare the selection with a full run.

**Outside this increment.** Claiming that unlinked requirements are unaffected or silently narrowing full verification. Generating graphs inside vt, language-specific parsers, symbol-level impact and using the graph in gates or badges.

**Tracking.** [#60](https://github.com/ignaciosp82/VeriTrellis/issues/60)

### 13.9. Advanced MCP Integration

Allow agents to request reviewed actions. The [server](openspec/specs/local-mcp/) exposes local read-only queries by default.

**Implemented behavior.** With `mcp.allow_verification_requests = true`, the server also offers `request_verification` and `get_request`. A request selects configured checks and a reason, and records the revision and a fingerprint of each operation. The MCP server never runs checks. A person reviews the request with [`vt requests`](docs/cli/requests.md), which resolves the plans in their own environment and prints an approval digest bound to the request, project, revision, profile, command, executable and environment. The approved run claims the request first, so an approval works once, and records the same evidence as `vt verify`. The request keeps its state, dates and evidence IDs as an audit record.

**Design choice.** Approval happens in the CLI, not in an MCP prompt, because clients can answer prompts on their own and because evidence belongs to the environment that ran it. A run started by the server process could look outdated in the person's terminal.

**Proposals.** `mcp.allow_mapping_proposals` and `mcp.allow_manual_evidence_proposals` are separate permissions for `propose_mapping` and `propose_manual_evidence`. They use the same requests, claim and audit record. A mapping proposal names tests that exist in the worktree or in a profile, and its approval covers the exact diff. A drafted review needs the name of the person who confirms it, because an agent must not record a review on its own judgment.

**Outside this increment.** Arbitrary shell commands.

**Tracking.** [#53](https://github.com/ignaciosp82/VeriTrellis/issues/53), [#64](https://github.com/ignaciosp82/VeriTrellis/issues/64)

### 13.10. Quality Gates

The [quality gate](README.md#quality-gates) evaluates current report evidence for local and CI decisions.

**Implemented behavior.** Evaluate maximum automated regressions and minimum verified percentage. Record observed values, thresholds and time-limited exceptions with owner and reason.

**Example.** `vt gate --policy release.toml --base HEAD~1 --format json`

**Dependencies.** Report metrics, explicit comparison base for regression rules and documented exit codes.

**Acceptance and verification.** Test exact thresholds, one violation, missing inputs and an expired exception. Require distinct pass, violation and indeterminate outcomes. Only a pass returns zero. Compare local and CI decisions for identical input.

**Outside this increment.** Changing stored evidence or silently waiving missing metrics.

### 13.11. Plugin and Adapter System

Allow new formats without core changes. Current adapters ship with vt.

**Proposed approach.** Pilot a versioned JSON interface for an external importer. Validate identifiers and schema before applying the import. Require an explicitly approved executable.

**Example.** `vt import --adapter example --input requirements.json`

**Dependencies.** A documented protocol, compatibility fixtures and execution controls.

**Acceptance and verification.** Compare a reference import with expected identifiers and criteria. Reject incompatible versions, malformed output and timeouts with no partial writes.

**Outside this increment.** Automatic plugin discovery or installation. Runners and exporters follow after the importer contract stabilizes. The JUnit XML runner (Section 13.16) already covers most test frameworks without a plugin.

**Tracking.** [#52](https://github.com/ignaciosp82/VeriTrellis/issues/52), [#63](https://github.com/ignaciosp82/VeriTrellis/issues/63)

### 13.12. Evidence Portability

Reuse evidence across CI jobs and developer machines. [`vt evidence export`](docs/cli/evidence-export.md) writes a signed bundle for one commit and [`vt evidence import`](docs/cli/evidence-import.md) records it in another workspace of the same project.

**Implemented behavior.** The ZIP bundle holds a versioned manifest with the project identity (`project.id`), the commit, configuration fingerprints, stable evidence identifiers and the SHA-256 of the evidence file. An Ed25519 signature covers the manifest. Import accepts only signers listed under `evidence.trust.keys` in the committed configuration, validates the whole bundle first and writes it in one transaction. Reimporting a bundle adds nothing. Imported evidence counts as current only when its execution context matches the local one: `strict` (default) also binds the platform and the executable or Docker image, `portable` binds the commit, criterion, mapping and declared profile. Other imported evidence stays historical.

**Example.** `vt evidence export --revision HEAD --output run.zip`

**Dependencies.** Stable evidence identifiers (schema version 7), a manifest schema and trusted keys in `veritrellis.toml`.

**Acceptance and verification.** Round-trip a run between clean workspaces. Reimport it without duplicates. Reject altered artifacts, path traversal, untrusted signers, unknown commits and foreign projects. Keep valid evidence historical when the current context differs.

**Outside this increment.** Transferring credentials, approving commands, granting trust based on a checksum alone, keyless signing (Sigstore) and re-exporting imported evidence.

**Tracking.** [#58](https://github.com/ignaciosp82/VeriTrellis/issues/58)

### 13.13. Test Quality Analysis

Identify unreliable checks. Existing history records individual attempts.

**Implemented behavior.** [`vt history --flaky`](docs/cli/history.md#flaky-checks) groups recorded attempts of active criteria by check (criterion, profile and selector), revision and execution context: the approved plan hash for local runs, which covers the environment, and the strict context for imported evidence, whose bundles carry no environment. A group with passes and failures is `FLAKY` once it has `quality.minimum_attempts` passing or failing attempts (2 to 1000, default 5) and `UNCONFIRMED` below that. Timeouts and execution errors are counted apart and never count as failures, so a timeout-only group is `NO_OUTCOME`. Text and JSON list the evidence IDs behind each flag; consistent groups are only counted unless `--all` is given. The `get_flaky_checks` MCP tool (Section 10.12) returns the same JSON. Read-only, no schema change.

**Example.** `quality.minimum_attempts = 5`, then `vt history --flaky`

**Dependencies.** Comparable execution fingerprints and retained attempts from Section 13.6.

**Acceptance and verification.** Replay a stable test, a mixed sequence and a timeout-only sequence. Flag only the mixed sequence with enough samples. Show execution errors separately and split observations after a context change.

**Outside this increment.** Automatically disabling tests or inferring redundancy from identical outcomes. Also not done yet: a repeat option for `vt verify`, flaky flags in `vt status`, reports, badges or gate policies, and grouping attempts of one shared batch run across criteria.

**Tracking.** [#55](https://github.com/ignaciosp82/VeriTrellis/issues/55)

### 13.14. Release Verification

Give maintainers a consolidated assessment for a release candidate. Current reports compare two revisions.

**Implemented behavior.** `vt release verify` resolves the base and target names to commits and requires the target to be the clean checked-out commit, because only evidence recorded there is current. It assembles scope (changed files, unknown impact, potentially affected requirements), requirement and criterion counts, confirmed regressions with base and target evidence, failing checks, missing evidence with its reason, the quality gate decision and every current evidence record with its commit, signer and report anchor (`--report-url` turns anchors into links). The release policy is a gate policy whose omitted rules default to 100 percent verified and zero regressions. The decision is APPROVED (exit 0), REJECTED (1) when the policy fails or failures make its minimum unreachable, or INCOMPLETE (2) when evidence is missing at the target, the project has no requirements or the policy is indeterminate. Missing evidence blocks approval even when a rule is waived. See [vt release verify](docs/cli/release-verify.md).

A base import snapshot can establish that a criterion is new. For a revised criterion, both executions must pass and the original definition alone must explain the difference in verification context. The release assessment lists those checks under `scope_changes`. The standalone gate and badges share this proof while reports preserve the raw comparison ([#109](https://github.com/ignaciosp82/VeriTrellis/issues/109)).

**Example.** `vt release verify --base v0.11.0 --target v0.11.1-rc.1 --policy release.toml`

**Dependencies.** Revision reports, quality gates and portable evidence for distributed builds.

**Acceptance and verification.** Compare a candidate with its predecessor. Run passing, regressing and incomplete candidates. Confirm every decision resolves to evidence for the intended commit and that missing required artifacts prevent approval.

**Outside this increment.** Publishing releases, signing binaries or overriding maintainer approval.

**Tracking.** [#56](https://github.com/ignaciosp82/VeriTrellis/issues/56)

### 13.15. Bounded MCP Responses

Keep MCP results small enough for agent context windows. On this repository, `get_project_status` returned about 43 KB for 66 requirements, and `list_requirements` without a filter repeated the same data.

**Implemented behavior.** `get_project_status` and `list_requirements` accept `summary`, which returns counts and requirement states without criteria, files or tasks. `list_requirements` returns pages in the status order (source, line, ID): `limit` from 1 to 200, 50 by default, with `total` and an opaque `next_cursor`. The cursor is bound to the revision, the state filter and a fingerprint of the requirements already returned, so a cursor from another revision, another filter or a changed requirement list is rejected. Without `summary`, `get_project_status` keeps its full result. The text content stays the compact JSON fallback the MCP specification recommends, now bounded by the page size. `get_verification_trend` accepts the same `summary`: on a project with 120 requirements it cuts the default 10-revision result from about 104 KB to 3 KB.

**Example.** `list_requirements` with `{"state": "FAILED", "limit": 20, "cursor": "<from previous page>"}`

**Dependencies.** The current read-only server and its output schemas.

**Acceptance and verification.** Page through a fixture with more requirements than one page and confirm every requirement appears exactly once. Reject a cursor from another revision. Confirm the summary counts match `vt status` and that full details stay available through `get_requirement_details`.

**Outside this increment.** Changing the CLI output or removing the current full-status query without a migration note.

**Tracking.** [#42](https://github.com/ignaciosp82/VeriTrellis/issues/42)

### 13.16. JUnit XML Results

Verify individual test cases from any tool that writes JUnit XML. Jest, Vitest, Node, gotestsum, Maven, Gradle, .NET, PHPUnit and pytest can all produce it, so one adapter gives case-level evidence across most languages.

**Implemented behavior.** The `junit-xml` result format gives each run an empty report directory through the `{report_dir}` argument placeholder and the `VT_JUNIT_REPORT_DIR` variable, locally and in Docker. The selector is the report's `classname::name`. Exactly one matching case is required, and its `failure`, `error` and `skipped` elements must agree with the exit status. Missing, duplicated, flaky and inconsistent cases give `ERROR`. A failed case records whether the report used a `failure` or an `error` element (schema version 8), shown as `FAILED (error)` in text and `failure_kind` in JSON. Reports are bounded and parsed without DTDs. See [JUnit XML reports](docs/configuration.md#junit-xml-reports).

**Example.** `result_format = "junit-xml"` with `command = ["python", "-m", "pytest", "--junitxml={report_dir}/r.xml", "tests/test_cart.py::test_total"]`

**Dependencies.** The approved-plan execution model and the Docker runner.

**Acceptance and verification.** Normalize reports captured from pytest, Node, Vitest, Jest, gotestsum, Maven, Gradle, PHPUnit and .NET. Reject missing, duplicated, malformed, oversized and linked reports without passing credit. Verify an example before and after a regression through the CLI, and check that reports never land in the worktree. The `docker-isolation` CI job runs a `junit-xml` profile in the real container.

**Outside this increment.** Storing report content as evidence and test discovery without execution.

**Tracking.** [#39](https://github.com/ignaciosp82/VeriTrellis/issues/39), [#40](https://github.com/ignaciosp82/VeriTrellis/issues/40)

### 13.17. Reusable Verification Profiles and Grouped Execution

**Shipped in [v0.11.0](https://github.com/ignaciosp82/VeriTrellis/milestone/7).** At commit `bbf90c1`, self-verification defines 120 profiles. Of these, 92 repeat the same Go command pattern across four packages. The [current shared-run rules](openspec/specs/safe-execution/spec.md) let multiple criteria reuse one check. The release extends this to distinct checks that a runner can execute together and identify individually.

**Profiles and selectors.** A reusable profile defines the runner, execution environment, timeout and isolation policy. The mapping identifies a test by its selector. Resolve a unique compatible profile or request an explicit choice when several match. Keep existing named profiles, custom commands and per-test exceptions usable. A test added to a supported package should need only a mapping when the existing profile covers it. [#135](https://github.com/ignaciosp82/VeriTrellis/issues/135) [#136](https://github.com/ignaciosp82/VeriTrellis/issues/136)

**Execution and evidence.** For example, two mapped Go tests in one package can share a single filtered `go test -json` invocation. Group only compatible plans on the same revision. Preview the exact selection, arguments and execution context. Revalidate every plan before launch and require fresh approval when the selection changes. Offer isolated execution and split groups that exceed command or runner limits. [#137](https://github.com/ignaciosp82/VeriTrellis/issues/137)

Match Go events by package and test, pytest results by node ID and JUnit XML cases by class and name. A completed run can include passes, failures and skips together. Require an unambiguous result for each approved selector and reconcile results with process completion. Treat missing, ambiguous or truncated output conservatively. Record the group's evidence atomically with a separate record for each mapped check. Exercise timeouts, compilation failures, fixture errors and partial reports. [#138](https://github.com/ignaciosp82/VeriTrellis/issues/138) [#139](https://github.com/ignaciosp82/VeriTrellis/issues/139)

**Adoption.** Discovery inspects tracked project metadata and test declarations without executing project code. Preview proposed profiles and migration edits before explicit application. Preserve custom settings and history, highlight incompatible evidence and make repeat application safe. MCP requests and agent skills expose the same selection and approval rules as the CLI: a preview shows resolved profiles, groups and ambiguity, a request can name a reusable group, and its approval covers the exact groups. [#140](https://github.com/ignaciosp82/VeriTrellis/issues/140) [#141](https://github.com/ignaciosp82/VeriTrellis/issues/141) [#142](https://github.com/ignaciosp82/VeriTrellis/issues/142)

**Acceptance and verification.** Resolve the self-verification configuration path separately on each side of the directory rename. Compare coverage, per-check results, history, gates and badges before and after migration. Exercise single, full and changed runs locally and in Docker. Benchmark identical selections in the repository and a larger fixture with cold and warm caches. Publish profile counts, process launches, elapsed time and peak memory alongside the environment and reproduction steps. The seven package and timeout combinations at the baseline are a planning estimate. Actual group counts depend on isolation and runner compatibility. The [grouping benchmark](docs/grouping-benchmark.md) records the results. [#134](https://github.com/ignaciosp82/VeriTrellis/issues/134) [#143](https://github.com/ignaciosp82/VeriTrellis/issues/143) [#144](https://github.com/ignaciosp82/VeriTrellis/issues/144)

**Outside this increment.** General runner plugins, automatic installation of discovered tools and inferring per-test passes from a generic command exit code.

### 13.18. Persistent Verification History

**Delivery status.** v0.12.0 introduced local SQLite history. [v0.13.0](docs/releases/v0.13.0.md) adds local diagnostics and tests the trust and privacy model. [The roadmap](ROADMAP.md#next-releases) schedules optional sharing for v0.14.0. The [architecture review for #209](openspec/changes/archive/2026-12-26-plan-history-delivery/design.md) traces existing reads and writes and proposes a provider boundary. Later targets are provisional. The names and settings below describe a design for future OpenSpec changes. Current behavior is defined by [EVD-001 through EVD-011](openspec/specs/evidence/spec.md), [the local schema](docs/data-model.md), [history queries](docs/cli/history.md) and [evidence portability](docs/configuration.md#evidence-portability).

#### Local storage and identity

**Internal model.** [#146](https://github.com/ignaciosp82/VeriTrellis/issues/146) implements [EVD-012](openspec/specs/evidence/spec.md#requirement-evd-012-preserve-history-relationships) in [history_model.go](internal/project/history_model.go). Resolve each record by project, kind and stable key. The current scope points to one import at a revision. Retirement changes membership in a later scope while prior runs and reviews keep their original scope. Each run selects criterion version, mapping version and case tuples. A launch belongs to one run and may yield zero or more observations. Only matching selected tuples may link to observations. An absent observation remains unknown even if another case passed. A review records its own decision, reviewer and fingerprint independently of process results.

Reject graphs with dangling references, duplicate membership or mismatched evidence before use. Validation indexes memberships and selections for linear traversal. The round-trip test uses JSON only as an in-memory test transport. Trusted ingestion, persistence and recovery remain separate work. Existing CLI and SQLite behavior is unchanged.

**Run identity.** [#147](https://github.com/ignaciosp82/VeriTrellis/issues/147) implements [EVD-013](openspec/specs/evidence/spec.md#requirement-evd-013-identify-individual-history-invocations) in [history_run.go](internal/project/history_run.go). Start each invocation once with its immutable scope, ordered check selection, one-based attempt number and start instant. Generate a fresh random 128-bit ID within its project even for identical retries. Set the end time and interruption flag before admission. A finished run may contain failed checks. An interrupted run may retain observations. Never supply outcomes for missing cases.

Replaying identical run metadata under its original project and ID succeeds without adding a record. Compare instants independently of timezone. Reject mismatched projects, conflicting metadata, invalid selections, missing times or reversed intervals without overwriting prior records. A scope cannot contain competing versions of a criterion. Multiple criteria may reference one case. The in-memory graph assumes a single writer and validated immutable definitions. This contract covers run metadata only. The SQLite integration below records local invocations. Remote publication remains separate work.

**Process attribution.** [#148](https://github.com/ignaciosp82/VeriTrellis/issues/148) implements [EVD-014](openspec/specs/evidence/spec.md#requirement-evd-014-separate-process-and-result-facts) in [history_process.go](internal/project/history_process.go). A launch owns a subset of its run’s checks. One observation per launch and case requires one evidence link for every matching assignment. The same case name can occur in different launches. Reject duplicate assignments, incompatible links, unknown outcomes and negative durations. A missing case produces no evidence even on exit zero. An absent case duration stays unknown. Sum launch durations once per process, rejecting overflow. The sum measures process time and can exceed wall time when commands overlap.

**Import membership.** [#149](https://github.com/ignaciosp82/VeriTrellis/issues/149) implements [EVD-015](openspec/specs/evidence/spec.md#requirement-evd-015-preserve-historical-definitions). Resolve a scope by import ID. A missing entry means no recorded import. An existing entry with zero members is a known empty scope. A member omitted from the run selection still counts in the original scope. Requirement and criterion keys survive edits through logical IDs. Their versions include content digests and each criterion binds its exact parent version. One import cannot mix versions of a parent. Reapplying an import ID with changed membership or revision fails. A replay preserves the current pointer. Restoration uses a fresh import ID and may reuse earlier versions.

**Configuration versions.** [#150](https://github.com/ignaciosp82/VeriTrellis/issues/150) implements [EVD-016](openspec/specs/evidence/spec.md#requirement-evd-016-preserve-verification-context) in [history_versions.go](internal/project/history_versions.go). The caller supplies digests of resolved definitions and existing plan, portable, strict and manual fingerprints. Keep each kind in a project-local table. An automated mapping binds criterion, profile version and case. A manual mapping binds criterion and manual fingerprint. Reject dangling references and changed definition payloads. Matching requires the original revision and mapping. Local checks compare approval, imported checks compare the requested portable or strict fingerprint. Missing required fingerprints cannot match. A profile revert can reuse a definition without reviving evidence from another revision. These helpers assume a validated graph. The caller still enforces source freshness, authorization and environmental checks. Internal keys follow the versioned encoding below. No command, database or bundle format changes here.

**Storage contract.** [#151](https://github.com/ignaciosp82/VeriTrellis/issues/151) and [#152](https://github.com/ignaciosp82/VeriTrellis/issues/152) implement [EVD-017](openspec/specs/evidence/spec.md#requirement-evd-017-scope-immutable-history-objects) and [EVD-018](openspec/specs/evidence/spec.md#requirement-evd-018-require-history-provider-guarantees) internally. The [#211 architecture decision](docs/architecture.md#history-storage-decision) documents canonical bytes, corruption handling, read-only access, capability negotiation, transaction boundaries, compatibility, rollback and rejected alternatives. The in-memory test provider and local SQLite adapter both exercise the common contract.

**Local SQLite provider.** [#153](https://github.com/ignaciosp82/VeriTrellis/issues/153) implements [EVD-019](openspec/specs/evidence/spec.md#requirement-evd-019-store-normalized-sqlite-history-locally). See the [schema and recovery notes](docs/data-model.md#normalized-local-history) and [transaction boundaries](docs/architecture.md#current-paths-and-transaction-boundaries). Publication is atomic for a single command group. Prior groups survive an interruption as partial history. Remote synchronization and new user-facing history queries are outside this change.

SQLite at `.veritrellis/state.db` remains the zero-configuration default. Local verification, queries and reports work offline. A history service resolves scope, latest applicable evidence, trends and comparisons for the CLI and MCP. A provider contract covers reads, atomic publication, capabilities and recovery. A separate synchronization layer transfers missing data. Providers may execute bounded queries directly or use a local index. Avoid requiring a full remote replica for one query.

| Record | Lifetime and identity |
| --- | --- |
| Project and revision | Stable project ID and original Git commit. Distinguish source, prepared snapshot and configuration digests. |
| Requirement and criterion | Stable logical identity with immutable content versions. Preserve retirement, restoration and original import membership. |
| Scope | Share identical membership sets. Record which import applied, including an explicit empty scope, independently of the selected checks. |
| Profile, mapping and context | Share identical definitions. Keep strict and portable context fingerprints, runner, platform and relevant isolation information. |
| Run | One project-scoped ID per invocation. Record revision, requested selection, timestamps, CI origin, job, platform, attempt and completion independently of pass or failure. |
| Process and result | One actual launch with its duration and exit status, then individual observed case results, timings, skips, failures and errors. Keep unknown case durations unknown. |
| Evidence and review | Stable evidence UIDs link results to criterion and mapping versions. Keep each manual decision, provenance, time and original fingerprint. |
| Artifact | Optional content referenced by digest, subject to privacy, retention and size policies. |

A grouped process running 100 cases produces 100 observed outcomes if all are reported. One case supporting five criteria has five links to the same observation. Missing cases receive no inferred pass. Repeating the same plan 100 times preserves 100 attempts. Transferring one attempt 100 times imports it once. Reject an existing ID with different content. Preserve ordering by original observation time and deterministic tie-breaking across imports. Retain the current distinction between an attempt, a revision trend and evidence eligible for a gate.

**Storage efficiency.** Normalize relational records. Canonicalize immutable objects by type and schema version and address them with SHA-256 within a project. Reverting a definition can reuse its old object. Never collapse separate observations. Use bounded transactions, indexed reads and versioned compressed packs for remote results. Evaluate Zstandard against realistic workloads. Fetch artifact bodies on demand. Bound decoding, object counts, expanded sizes and memory before trusting an input.

**Verification batches.** [#210](https://github.com/ignaciosp82/VeriTrellis/issues/210) implements EVD-047. The [write transaction](docs/architecture.md) still spans revalidation, command execution and recording. Only committed results enter the shared cache. Keep orchestration in project and defer a separate provider package until a second backend demonstrates a benefit.

For 256 distinct selectors, `BenchmarkVerificationGroupSelection` went from 106.2 ms to 2.6 ms and from 26.0 MB to 0.71 MB allocated per batch by indexing launches once. These are local medians of three 300 ms samples on Linux amd64 (EPYC 9V74). They include construction, lookup and simulated cache writes, excluding Git, process execution and SQLite.

**Storage efficiency and diagnostics.** [#155](https://github.com/ignaciosp82/VeriTrellis/issues/155) and [#156](https://github.com/ignaciosp82/VeriTrellis/issues/156) implement EVD-021 and EVD-022. [Schema 15](docs/data-model.md#fact-storage-and-accounting) keeps fact keys independently addressable and batches writes within the existing transaction. The CLI distinguishes savings from definition reuse and compression from the size of the whole database.

**Legacy compatibility.** [#154](https://github.com/ignaciosp82/VeriTrellis/issues/154) implements [EVD-020](openspec/specs/evidence/spec.md#requirement-evd-020-preserve-legacy-evidence-during-sqlite-upgrades) with [schema 14](docs/data-model.md#legacy-evidence-and-migration). The original automated and manual evidence remains authoritative. Local UID links are optional and require verified observations. A failed upgrade rolls back the schema and the links together.

**Migration.** Apply transactional schema upgrades following [the compatibility policy](docs/stability.md). Keep UIDs, original times, signer and import metadata, review details, historical scope, scan and mutation results and existing bundle interoperability. Preserve unknown legacy run boundaries as unknown. Do not silently promote local row IDs to cross-workspace identities. Surface omissions for records that cannot be matched. Test interruption, recovery, older supported readers where applicable and rejection of newer unsupported schemas.

**Tracking.** [#146](https://github.com/ignaciosp82/VeriTrellis/issues/146) [#147](https://github.com/ignaciosp82/VeriTrellis/issues/147) [#148](https://github.com/ignaciosp82/VeriTrellis/issues/148) [#149](https://github.com/ignaciosp82/VeriTrellis/issues/149) [#150](https://github.com/ignaciosp82/VeriTrellis/issues/150) [#151](https://github.com/ignaciosp82/VeriTrellis/issues/151) [#152](https://github.com/ignaciosp82/VeriTrellis/issues/152) [#153](https://github.com/ignaciosp82/VeriTrellis/issues/153) [#154](https://github.com/ignaciosp82/VeriTrellis/issues/154) [#155](https://github.com/ignaciosp82/VeriTrellis/issues/155) [#156](https://github.com/ignaciosp82/VeriTrellis/issues/156) [#157](https://github.com/ignaciosp82/VeriTrellis/issues/157)

#### Security and privacy boundaries

The [history threat model](docs/history-threat-model.md) maps each planned policy to enforcement points, negative tests, residual risks and recovery steps.

Treat imported data, indexes, branches, agent input and PR code as untrusted. A valid signature authenticates a statement. Eligibility also requires an authorized publisher, trustworthy execution provenance, project and scope binding, revision and compatible context. Preserve existing strict matching by default and explicit portable matching. A storage administrator cannot grant verification authority by writing a record. Keep [keyless bundle signing and re-export](https://github.com/ignaciosp82/VeriTrellis/issues/58) separate.

| Threat | Required control and failure behavior |
| --- | --- |
| Impersonation or cross-project disclosure | Isolate credentials, namespaces, reads, writes and deduplication by project. Check signer authority against protected policy independent of incoming content. Deny mismatches. |
| Alteration, replay or incomplete uploads | Bind the [signed manifest](docs/history-threat-model.md#signed-history-envelope-v1) to run, attempt, source, snapshot, scope, configuration, mappings, context, results and artifact digests. Verify all required references before activation. Reject conflicting identities. |
| Deletion or replay of an older valid archive | Compare signed checkpoints against a trusted independent anchor. Report freshness as unknown without an anchor. Block decisions requiring a guarantee the provider cannot establish. |
| Leaked credentials or private results | Allowlist [shared fields](docs/history-threat-model.md#history-disclosure). Exclude secrets, environment dumps, source, raw console logs and absolute paths by default. Restrict personal and vulnerability details. Review public summaries separately. |
| Hostile input or excessive resource use | Reject path escapes, invalid formats, unsupported versions and excessive payloads. Limit concurrency and retries. Import never executes commands. |
| Untrusted jobs and agents | Keep remote access read-only or absent by default. Isolate credentials from subprocesses and untrusted code. Restrict access outside the CLI as well. |

**Roles.** [Readers](docs/history-threat-model.md#shared-history-permissions) query authorized data. Publishers append automated runs. Reviewers submit manual decisions. Maintainers rebuild indexes, compact and back up. Administrators control access, destructive retention and recovery. Combine roles explicitly. No ordinary role edits published evidence. Append linked corrections. Use provider permissions to enforce restrictions and report any gaps, including direct access outside vt.

**Credentials and key lifecycle.** Use native credentials, protected references, workload identities or short-lived tokens where available. Require verified TLS or SSH for remote transports and appropriate OS permissions for local stores. Keep credentials out of tracked configuration, arguments, diagnostics and evidence. Separate signing keys from storage access. Active keys may sign within scope. Retired keys require independently established publication times for earlier evidence. Quarantine affected evidence after revocation and reassess gates without erasing the audit trail.

**Policy presets.** Local relies on OS permissions and requires no account. Team adds signed sharing, scoped roles and audit events. Enterprise requires independently verified freshness, recovery and provider audit controls with managed identities where supported. Require explicit provider support for mandatory protections. A missing capability must never appear as a successful check. Record [audit decisions](docs/history-threat-model.md#audit-decisions) with identity, operation, project, time, target and decision for publication, rejection, imports, administrative changes and recovery. Keep audit records separate from results and use provider logs for direct access.

**Tracking.** [#158](https://github.com/ignaciosp82/VeriTrellis/issues/158) [#159](https://github.com/ignaciosp82/VeriTrellis/issues/159) [#160](https://github.com/ignaciosp82/VeriTrellis/issues/160) [#161](https://github.com/ignaciosp82/VeriTrellis/issues/161) [#162](https://github.com/ignaciosp82/VeriTrellis/issues/162) [#163](https://github.com/ignaciosp82/VeriTrellis/issues/163) [#164](https://github.com/ignaciosp82/VeriTrellis/issues/164) [#165](https://github.com/ignaciosp82/VeriTrellis/issues/165)

#### Shared history and synchronization

An optional `[history]` configuration selects one shared backend and its location. Keep local observations separate from the [official view](docs/history-threat-model.md#official-history-eligibility). Apply [signing key rotation](docs/history-threat-model.md#signing-key-rotation) before accepting shared evidence. Default to explicit synchronization. Scope publication by branch, tag and identity. Keep failed and incomplete attempts distinguishable. Use credential references only. The following example illustrates a future private history repository.

```toml
[history]
backend = "git"

[history.git]
url = "git@github.com:example/private-history.git"
branch = "vt-history"

[history.publish]
branches = ["main"]
tags = true
pull_requests = false
```

- **Filesystem.** Support explicit directories, mounted volumes and network shares. Verify containment, ACL expectations, locking and atomic update guarantees. Disable unsafe writes and explain unsupported guarantees.
- **Git.** Use an isolated orphan branch or dedicated repository through native SSH or HTTPS credentials. Preserve the active branch, index and working tree. Never fall back to publishing private data to the source repository. Use a separate private remote for VeriTrellis evidence and publish only reviewed summaries.
- **Format.** Version the repository manifest, project-scoped objects, compressed packs and signed run manifests. Derive indexes for revisions, requirements and release references. Rebuild them from verified records. Preserve the current standalone bundle format separately.
- **Publication.** Discover missing objects, stage and verify dependencies, then atomically publish the manifest or reference. A fully published record may explicitly describe an interrupted run. An interrupted upload must never look complete. Reconcile concurrent writers with conditional updates or fast-forward retries, bounded backoff and no forced pushes.
- **Retrieval.** Select by revision, tag, branch, date or count. Validate identity, signatures, dependencies and applicable permissions before local activation. Preserve the original signer, timestamps and trust classification. Indicate gaps and unavailable artifacts. Resume interrupted transfers and avoid retransmitting existing objects.
- **Acceptance.** Exercise a clean second clone, repeated transfers, races, wrong projects, invalid credentials, compromised archives, rollback and lost connectivity on Windows, Linux and macOS. Record network share protocols actually tested and any unsupported guarantees.

**Tracking.** [#166](https://github.com/ignaciosp82/VeriTrellis/issues/166) [#167](https://github.com/ignaciosp82/VeriTrellis/issues/167) [#168](https://github.com/ignaciosp82/VeriTrellis/issues/168) [#169](https://github.com/ignaciosp82/VeriTrellis/issues/169) [#170](https://github.com/ignaciosp82/VeriTrellis/issues/170) [#171](https://github.com/ignaciosp82/VeriTrellis/issues/171) [#172](https://github.com/ignaciosp82/VeriTrellis/issues/172) [#173](https://github.com/ignaciosp82/VeriTrellis/issues/173) [#174](https://github.com/ignaciosp82/VeriTrellis/issues/174) [#175](https://github.com/ignaciosp82/VeriTrellis/issues/175) [#176](https://github.com/ignaciosp82/VeriTrellis/issues/176) [#177](https://github.com/ignaciosp82/VeriTrellis/issues/177)

#### History delivery and validation

The following sequence depends on the provider contract and trust model. Schedule later work only after reviewing the preceding evidence. Analytics can proceed once representative history exists, independently of optional providers.

**v0.15.0 — Persistent CI.** Implement GitHub Actions and GitLab CI templates. Map temporary self-verification snapshots to the real source commits on both sides. Resolve the intended comparison base and reuse only complete, authorized and compatible baseline evidence. Otherwise verify that base or report an unavailable comparison. Always assess the current revision independently. Preserve failed attempts and original CI exit status, report publication errors separately and never turn missing data into a pass.

Run untrusted code without publishing secrets. A protected job must validate the authorized repository, event, workflow, revision, approved selection, result provenance and completeness before signing. Avoid executing PR code in that job. Prefer short-lived credentials. Default official publication to trusted main and release runs. Validate cold start, reuse, regression, recovery, retry, changed profile, platform mismatch, interrupted and concurrent publication and clean-clone recovery on the JavaScript pilot and VeriTrellis.

**v0.16.0 — SQL.** Start with PostgreSQL, then validate MySQL, MariaDB and SQL Server separately on local and remote deployments. Use transactional migrations, project-scoped keys, read-only roles, verified connections and server-side queries. Test concurrent publishers, connection loss, transaction rollback, isolation and parity with SQLite. List only tested managed-service combinations.

**v0.17.0 — Cloud objects.** Implement S3 and configurable compatible endpoints, Azure Blob and Google Cloud Storage. Validate MinIO, Cloudflare R2 and other compatible services individually. Use scoped native identities, temporary credentials where possible, encryption at rest, conditional writes and resumable transfers. Test incomplete uploads, throttling, credential expiry and two writers. Report requests, transferred bytes, cost assumptions and binary size. Separate emulator results from live validation.

**v0.18.0 — Lifecycle.** Keep all results by default. Allow separate artifact policies, protected releases, pinned runs, time and count policies and capacity warnings. Preview impact and require explicit approval for deletion. Collect only unreachable objects after accounting for concurrent uploads and protected references. Distinguish logical Git retention from physical space recovery through planned repository rotation. Test compaction, index rebuilding, independent backup, restore, key rotation and provider migration. Preserve the source until separately retired. Compare UIDs, times, signatures, links, queries and gates before cutover. Evaluate optional client-side authenticated encryption after project-local deduplication and compression, including metadata leakage, key recovery and remote query limits.

**v0.19.0 — Analytics.** Add interactive HTML filters, JSON and bounded read-only MCP queries for requirement timelines, scope changes, coverage, evidence age and type, flaky groups, regressions, recovery time, release comparisons and duration percentiles. Separate retries from revisions, infrastructure errors from failures and missing ranges from observed results. Reconcile dashboards with raw attempts. Require comparable baselines and explicit missing-data policy for historical gates. Validate access control and redaction on every output.

**v0.20.0 — Extensibility.** Publish a versioned external provider protocol, development guide and conformance suite. Evaluate HTTP, SFTP, WebDAV and OCI registries against demand and guarantees. Require explicit provider approval, process isolation, scoped credentials, bounded messages and compatibility negotiation. Defer a hosted service, bespoke user directory, cross-project deduplication, replication and specialized analytics stores.

**Proposed CLI.** Keep existing `vt history <id>`, `--trend` and `--flaky` behavior. Reserve subcommand names only after resolving ambiguity with requirement IDs and testing compatibility.

| Area | Proposed operations under `vt history` |
| --- | --- |
| Setup and health | `init`, `providers`, `status`, `stats`, `doctor --security` |
| Transfer and validation | `push`, `pull`, `sync`, `verify` |
| Inspection | `runs`, `show`, `compare` |
| Maintenance | `backup`, `restore`, `migrate`, `compact`, `prune`, `gc`, `rebuild` |

**Package checks.** [#275](https://github.com/ignaciosp82/VeriTrellis/issues/275) strengthens DST-004. Reject blank source licenses and check the archived TAR permissions before extracting the executable. Enumerate dependency notices with the same VCS stamping disabled as in the build.

**Candidate integrity.** [#245](https://github.com/ignaciosp82/VeriTrellis/issues/245) covers EVD-025 and DST-005. Compact reads compare linked evidence identities, profile and context to the snapshot. Release automation verifies the exact local file set and uploaded draft digests. See [upgrade notes](docs/releases/v0.12.0.md).

**Compact capture.** [#242](https://github.com/ignaciosp82/VeriTrellis/issues/242) implements [EVD-024](openspec/specs/evidence/spec.md#requirement-evd-024-store-large-sqlite-groups-compactly). [Schema 16](docs/data-model.md#compact-capture-in-schema-16) batches evidence, shares immutable templates and replaces repeated UID indexes with integer links for complete large groups.

**Measurements.** [#157](https://github.com/ignaciosp82/VeriTrellis/issues/157) adds [EVD-023](openspec/specs/evidence/spec.md#requirement-evd-023-verify-sqlite-history-parity-and-cost). See [history benchmarks](docs/history-benchmark.md) for workload boundaries, decision parity, results and misses.

**Measurement plan.** Use 150 checks × 100 runs, 2,000 × 500 and 20,000 × 1,000. Include repeated and changing definitions, manual reviews, mixed outcomes and partial selections. Compare the previous SQLite model on documented hardware with cold and warm caches. Record disk usage, peak memory, launch costs, latency, request counts and bytes. Measure compression and deduplication separately.

[Advisory comparisons](docs/benchmark-comparisons.md) ([#214](https://github.com/ignaciosp82/VeriTrellis/issues/214)) reuse the grouping and migration fixtures. Measure cold requirement reads (#247), grouped memory (#248) and full snapshot validation (#249) separately. A requirement query cannot establish full snapshot performance.

[Requirement reads (#247)](docs/history-benchmark.md#paired-requirement-reads-against-v0120) share a read transaction with the schema and ownership checks. From schema 11, query automated and manual evidence by requirement, retain summary validation and merge by timestamp, kind and ID before computing previous results. Earlier schemas use the detailed reader. The paired 1M cold median reached 240.54 ms, but individual series still exceeded 250 ms.

The [physical layout experiment for #247](docs/history-layouts.md) compares schema 16 with a covering index and two clustered keys. The [native short-key prototype](docs/native-history.md) improves cold requirement reads but regresses grouped writes and snapshot validation. Production stays on schema 16. The experimental build owns a distinct application ID. Signed imports in both layouts require one affected row per new record to prevent [partial imports (#253)](https://github.com/ignaciosp82/VeriTrellis/issues/253).

Grouped capture sizes working maps from the plan and reuses profile identities within the invocation. Compact templates retain their canonical JSON bytes. The default writer stops at the payload limit and oversized templates take the existing graph path before any compact rows are written. A self-linked result uses its already checked evidence UID. Distinct results still require a bounded UID lookup and full attribution validation. See [grouped memory and link measurements](docs/history-benchmark.md#grouped-writes-and-link-validation-248-249-247).

The [cold read review](docs/history-benchmark.md#cold-read-review-after-snapshot-hardening) measured a 240.54 ms pooled median at one million outcomes. One series exceeded 250 ms. Keep schema 16 pending repeatable evidence of a better tradeoff.

The [validated fixture rerun](docs/history-benchmark.md#cold-reads-with-validated-fixtures) for [#247](https://github.com/ignaciosp82/VeriTrellis/issues/247) checks all seeded evidence fields (EVD-048). All three 1M cold medians met 250 ms. Warm medians improved at each scale. The 20M cold regression of 8.7% remains a separate performance risk.

The full snapshot reader checks that fact identities are text and keeps unmatched definition references visible so a missing definition always fails validation. Signed evidence import checks the opposite evidence table for a conflicting UID before inserting or counting a duplicate. Both checks run in the import transaction, including previews.

The [snapshot SQL profile](docs/history-benchmark.md#snapshot-sql-and-column-transfer-249) separates SQLite execution from column conversion. Each branch projects a payload only when its byte count fits the limit. The compound query retains one row cap. This avoids an outer BLOB cast while preserving per-access integrity checks.

For [sequential snapshot reads](docs/history-benchmark.md#sequential-snapshot-validation-249), a transaction retains at most one validated compact template and an index mapping each check to the first position for its selector. The reader owns the read transaction and verifies the digest before caching. Once the full snapshot passes link validation, the same project and manifest can reuse that definition without transferring its payload. The SQL join still checks the reference, TEXT keys and stored size. Writes never skip the payload. A later transaction starts empty. Every visitor owns its mutable collections. The first validation proves that every selector has evidence for all its assignments or none. Context IDs fix that presence in the template. The reader checks outcome values and agreement on every attempt. Changes to run validation must cover both the full and cached paths.

At one million outcomes the [history budgets](docs/history-benchmark.md#history-budgets) are under 250 ms for one requirement, under 500 ms for a summary of 100 recent run headers and under three seconds for full reconstruction of 100 runs with 200,000 outcomes. Under two seconds is the stretch goal for full reads. Measure both first and repeated reads. The header benchmark does not establish evidence integrity or expose a new command.

A verified compact template supplies a batch of expected link fields for the current transaction. The validator checks each row against its attempt UID and falls back to identity lookups when row order differs. It never keeps another run's results.

Other targets include under two seconds for 10,000 local writes, a 50% storage reduction on highly repetitive fixtures and under 10% slowdown for existing commands. Publish misses as well as successes. Hard requirements are zero lost attempts, no duplicated imports, no retransmitted evidence objects on unchanged sync and equivalent decisions for the same trusted inputs.

## 14. First Release Scope (MVP)

The first release focuses on a reliable verification engine. Its scope includes:

1. Project initialization.
2. File discovery and recognition of the sources in Section 2.4.
3. Requirement import from the documented formats in Section 2.4.
4. A data model for requirements and acceptance criteria.
5. Links between requirements, tasks, files, and tests.
6. Execution of configured verification commands.
7. Initial pytest support and authorized command profiles for other languages and frameworks.
8. Automated and manual evidence records.
9. A deterministic status engine.
10. Basic change detection with Git.
11. Impact analysis based on explicit links.
12. Initial regression detection by comparing results.
13. A functional CLI.
14. Markdown and JSON reports.
15. SQLite persistence.
16. A secure execution policy.
17. Unit and integration tests for VeriTrellis itself.
18. Technical documentation.
19. An end-to-end usage example.
20. Architecture ready for MCP and external tools.
21. Downloadable `vt` executables for Windows, macOS, and Linux.

The MVP includes file-based SpecTorque import. Subsequent work delivered the local read-only MCP server and standalone HTML reports. Sections 13.4 and 13.9 cover proposed AI assistance and authorized MCP actions.

## 15. Project Acceptance Criteria

These criteria record the original release goals and subsequent integrations. The [current specifications](openspec/specs/) define delivered behavior.

### CA-001. Initialization

Given an existing Git project, running `vt init` creates configuration and storage while leaving application code intact.

### CA-002. Import

Given a representative artifact from each supported source (Spec Kit, Spec Kitty, OpenSpec, Kiro, BMAD, ZeeSpec, SpecTorque output, generic Markdown, and the native structured format), `vt scan` recognizes the format and `vt requirements import` can import identifiable requirements. Preserve source, IDs, and acceptance criteria where present. Report ambiguity and leave source files intact.

### CA-003. Automated Criterion Without Tests

Given an automated criterion with no linked tests, the requirement stays below `VERIFIED`.

### CA-004. Passing Test

Given a requirement linked to an executable test, the system records evidence when the test succeeds on the analyzed revision.

### CA-005. Failing Test

Given a test linked to a requirement, the system records a failure and reflects it in the requirement state.

### CA-006. Traceability

Given a requirement, users can inspect its acceptance criteria, tasks, files, tests, and evidence history.

### CA-007. Stale Evidence

When code changes after verification, earlier evidence remains historical until the current revision is verified.

### CA-008. Regressions

When a verified requirement stops passing its tests, VeriTrellis detects and reports the regression.

### CA-009. Security

Given arbitrary commands in a Markdown document, discovery, import, and verification treat them as data. A profile that lacks authorization or required isolation remains blocked.

### CA-010. Reproducibility

The same verification context and normalized results produce the same states and metrics.

### CA-011. Reporting

A verification run can produce both Markdown and JSON reports using the same normalized results.

### CA-012. Independence

The system works without AI services or installed specification tools.

### CA-013. MCP

Claude Code, Codex, and OpenCode should be able to launch the local server over `stdio` and query the state shown by `vt status --format json` for the same project and local execution context. For Docker profiles, the server returns historical evidence and `vt status` checks whether it is current.

### CA-014. Integration

Given a mapped task and implementation file, `vt requirement <id>` shows their links to the requirement alongside its checks and evidence. Source documents remain intact.

### CA-015. Manual Review

A pending manual criterion prevents `VERIFIED` even when all automated criteria pass. A satisfactory current manual review allows `VERIFIED` when the other criteria are satisfied and no blockers remain.

### CA-016. Distribution

On each supported target, in a clean environment without Go, Python, or Node.js, the published executable can run `vt scan` and `vt status` against an initialized example project.

### CA-017. Verification Across Languages

The workflow records individual pytest case evidence in a Python project and evidence from an authorized generic profile in at least one project in another language. Both workflows produce status and reports through the same engine.

## 16. Delivery History

The original plan delivered the MVP in six phases: foundations, requirements engine, verification engine, Git and regressions, reporting, and stabilization. Later work shipped by release. Pending work is planned in [GitHub milestones](https://github.com/ignaciosp82/VeriTrellis/milestones), as described in the [roadmap](ROADMAP.md). Each capability needs an OpenSpec change and verification with vt before it is considered delivered.

| Release | Highlights |
| --- | --- |
| [v0.1.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.1.0) | MVP: configuration, SQLite storage, requirement import, test mappings, authorized verification profiles, evidence, status engine, Git change detection, explicit impact, regressions, Markdown and JSON reports, binaries for Windows, macOS and Linux. |
| [v0.2.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.2.0) | Approved full verification batches, explicit importer selection, standalone HTML reports, GitHub Actions summaries. |
| [v0.3.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.3.0) | Per-requirement verification history, evolution between revisions, pull request summaries, JavaScript CI pilot on GitHub Actions and GitLab. |
| [v0.4.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.4.0) | Quality gates (13.10), verification badges (13.7), interactive HTML report, requirement retirement on reimport, MCP server improvements, importer hardening, Apache-2.0. |
| [v0.5.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.5.0) | JUnit XML results (13.16), dependency scanning with OSV-Scanner (13.2), evidence portability (13.12), verification trend (13.6), indirect impact (13.8), agent skill for every Agent Skills client with safe updates. |
| [v0.5.1](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.5.1) | Fix: a dependency graph that is invalid only at the base revision no longer blocks `vt diff` and `vt verify --changed`. |
| [v0.6.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.6.0) | Bounded MCP responses (13.15): summary mode and paginated `list_requirements`; `get_verification_trend` MCP tool and trend chart in the HTML report (13.6). |
| [v0.7.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.7.0) | Native OSV-Scanner results with `security.minimum_severity` (13.2), govulncheck on VeriTrellis's own Go module, a security badge, and `vt gate` plus badges in the downstream CI templates (13.5). |
| [v0.8.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.8.0) | Release verification with verified scope changes, `vt history --flaky`, stricter evidence and dependency checks, and [v1.0 stability commitments](docs/stability.md). |
| [v0.9.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.9.0) | Native govulncheck results and Go modules in the security badge (13.2), gates and badges that recognize verified scope changes (13.10), faster batches, status, MCP pages and release checks on large projects, and builds with Go 1.27.5. |
| [v0.10.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.10.0) | Mutation reports as evidence and their badge, `vt suggest` for criteria without tests, and agent requests through MCP that a person approves: verification runs, test mappings and manual reviews. |
| [v0.11.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.11.0) | Reusable verification profiles, selector discovery and migration, grouped execution with per-check evidence, and stricter requirement imports. |
| [v0.11.1](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.11.1) | Import nested OpenSpec Requirements sections without including sibling notes. See the [upgrade instructions](docs/cli/requirements-import.md#nested-openspec-sections). |
| [v0.12.0](https://github.com/ignaciosp82/VeriTrellis/releases/tag/v0.12.0) | Local SQLite history, compact evidence, grouped publication and history diagnostics. [Back up before upgrading](docs/releases/v0.12.0.md). |

## 17. Out of Scope

VeriTrellis verifies, documents, and demonstrates the degree to which software meets its requirements. The following are outside its scope:

- Replacing specification tools or test frameworks
- Implementing features in the application under verification
- Guaranteeing that software is defect-free
- Treating compilation as proof of correctness
- Treating a requirement as verified without evidence
- Automatically creating and approving its own tests
- Running arbitrary commands suggested by agents
- Requiring an AI API or an external service account
- Automatically modifying application code in the MVP
- Directly coordinating multiple agents

## 18. Quality Requirements for VeriTrellis

[Offline acceptance #273](https://github.com/ignaciosp82/VeriTrellis/issues/273) verifies IMP-004-01 as UID 65532 with networking disabled. Only disposable inputs inside a private temporary directory receive explicit modes. CI starts with umask 077 and checks that the original executable retains mode 0700.

Develop VeriTrellis using its own requirements, acceptance criteria, tests, and evidence. The project should have:

- Modular architecture and static typing
- Strict input validation and centralized error handling
- Structured logging and database migrations
- Unit, integration, and end-to-end CLI tests
- API documentation and compatibility across versions, as committed in [stability and compatibility](docs/stability.md)
- Automated CI with `gofmt` and `go vet`
- Security tests and documented test coverage

Use coverage percentages alongside other quality measures. Verify the consistency of status evaluation, evidence storage, execution policy, and Git revision analysis in particular.

### 18.1. Requirements Management with OpenSpec

VeriTrellis uses [OpenSpec](https://github.com/Fission-AI/OpenSpec) to manage its requirements. This document preserves the product vision, architecture, and intended scope. The [current OpenSpec specifications](openspec/specs/) are organized by capability. Section 15 records the original acceptance criteria for those specifications. Once a criterion is represented in OpenSpec, use its OpenSpec definition as the reference for current behavior.

- Start with requirement import (CA-002), then extend the process to traceability, safe execution, and evidence. Write Given/When/Then scenarios with a precondition, an action, and an observable outcome.
- Give requirements and scenarios stable IDs using an OpenSpec-compatible repository convention. Keep `CA-xxx` references where relevant. `vt` mappings use scenario IDs so a title change preserves the test link.
- Open a proposal in `openspec/changes/` for each behavior change. Review the proposal, affected requirements, code, and tests in the same pull request. After approval and integration, update the current specifications and archive the proposal.
- Run `go test ./...` in CI from the start. Once import and evidence recording are available, use `vt` on its own repository to import current specifications and query each scenario against its evidence.
- OpenSpec governs VeriTrellis development. Projects using `vt` can choose any of the sources in Section 2.4.

## 19. Implementation Guidance

Build a maintainable, tested, and documented verification engine for existing software projects.

1. Review this design before implementing changes.
2. Identify the components, dependencies, and data contracts.
3. Define the technical architecture.
4. Distinguish required MVP work from future features.
5. Check input formats and adapter contracts against documentation or representative artifacts. Use interfaces that can be verified.
6. Use a separate adapter and document its limits when an integration has no stable interface.
7. Build the deterministic core and its tests first.
8. Keep AI provider dependencies to what the feature requires.
9. Keep execution controls in place throughout development.
10. Mark simulated or incomplete features accurately.
11. Test implemented features.
12. End each phase with technical validation.
13. Update documentation as the code evolves.
14. Use clear interfaces and typed data models.
15. Justify any scope expansion.

The foundational documentation consists of [architecture](docs/architecture.md), the [data model](docs/data-model.md), the [implementation plan](docs/implementation-plan.md), and [security](docs/security.md). Use these documents before implementing a capability, and plan the work through the [roadmap](ROADMAP.md).

**Success criterion**. A user can open a supported software project, initialize VeriTrellis, import requirements, link tests, run verifications, and produce a report grounded in evidence. The report shows which features satisfy their specifications, which fail, and which remain unproven.
