# VeriTrellis Design and Roadmap

This document records the product vision, proposed architecture, release scope, and development roadmap. It includes planned capabilities and illustrative designs. The [current OpenSpec specifications](openspec/specs/) define the behavior VeriTrellis is expected to support today.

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
10. **Interoperability.** VeriTrellis can work alongside SpecTorque, Agent Braid, and other development systems.

## 2. Relationship to the Existing Ecosystem

VeriTrellis is designed to complement SpecTorque and Agent Braid.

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

### 2.2. Agent Braid Integration

Agent Braid analyzes interactions, dependencies, and potential conflicts between tasks performed by different agents. VeriTrellis can use that task information to relate tasks to implementation results.

The integration should:

- Import task identifiers.
- Identify tasks related to each requirement.
- Record responsible agents when the information is available.
- Identify code changes associated with tasks.
- Verify task outcomes.
- Detect regressions after changes are integrated.
- Record evidence that tasks satisfy their acceptance criteria.

Agent Braid retains responsibility for coordination. VeriTrellis adds verification after implementation and as changes continue. The integration uses documented formats and adapters so it is independent of Agent Braid's internal data structures.

### 2.3. Independence

VeriTrellis must work with neither integration installed. It supports:

- Projects with conventional Markdown specifications
- Projects without a prior planning system
- Projects developed by a single agent or multiple agents
- Projects developed by programmers without agents

### 2.4. Requirement Sources

The MVP should recognize requirements from Spec Kit, Spec Kitty, OpenSpec, Kiro, BMAD, ZeeSpec, SpecTorque output files, and generic Markdown. It should also accept VeriTrellis's native structured import format.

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

`vt` verifies projects independently of their language and framework. Runners execute external checks in the project environment and normalize results. The MVP includes a pytest adapter and generic profiles for other frameworks, build commands, and artifact checks.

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

Represents a development task. It may come from Agent Braid or another system.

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

[integrations.agent_braid]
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

Types describe the purpose of a check. In the MVP, pytest and authorized project commands cover automated checks, and the CLI records manual reviews. Add specialized adapters as needed.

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

The initial agent integration uses one shared skill. Install it with `vt integrate --agent claude-code|codex|opencode`. The skill guides agents through linking test selectors to scenarios, reviewing JSON verification plans, and consulting report evidence. The three agents use the same `vt` executable from the project root.

The client starts `vt mcp serve --project <path>` over MCP `stdio`. Standard output carries the protocol, and diagnostics go to standard error. See the [architecture guide](docs/architecture.md#local-mcp-server) for Codex and OpenCode setup. Compatible agents, including Claude Code and Codex, should be able to query verification without direct database access.

The initial MCP release exposes the read-only queries in Sections 10.1 through 10.6 and 10.9. It exposes historical Docker evidence, while `vt status` checks whether that evidence is current. Execution, AI proposals, and writes are planned for later iterations.

### 10.1. get_project_status

Returns the project's overall verification status.

### 10.2. list_requirements

Lists requirements with an optional status filter.

### 10.3. get_requirement_details

Returns the requirement, its acceptance criteria, and associated evidence.

### 10.4. list_failed_verifications

Returns failed checks.

### 10.5. get_requirement_coverage

Shows which requirements have test coverage and which criteria are pending.

### 10.6. get_affected_requirements

Takes a list of modified files and returns potentially affected requirements.

### 10.7. verify_requirement

Planned tool for requesting verification of a specific requirement. It must enforce execution policies and request authorization where required.

### 10.8. propose_missing_tests

Planned tool for analyzing acceptance criteria and proposing missing tests. Proposals require review before implementation or execution.

### 10.9. get_latest_evidence

Returns the most recent records for a requirement.

### 10.10. register_manual_evidence

Planned tool for recording a manual verification with its description, author, date, and outcome.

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

## 13. Delivered Capabilities and Next Increments

Each section records the available behavior, the next proposed increment, and how to verify it. The [current OpenSpec specifications](openspec/specs/) define delivered behavior.

### 13.1. Mutation Testing

The [HTTP mutation pilot](examples/http-contract/#mutation-pilot) runs three controlled changes in temporary copies and reports `KILLED`, `SURVIVED`, and `ERROR`. `vt` verifies the expected classifications, and the pilot writes the detailed JSON separately.

The next increment would consume the structured output of an existing mutation tool. Verify on a small fixture that detected mutations, survivors, and execution errors can be traced to the selected revision and test, and that execution errors do not count as detections.

### 13.2. Security Testing

The next increment is a dependency scanning pilot. A mapped check runs an approved scanner against a committed lockfile and applies an explicit severity policy. The report identifies the affected dependency and advisory for a policy violation and records an incomplete scan as an execution error.

Verify three deterministic cases in CI using scanner report fixtures: a completed scan that meets policy, a completed scan with a finding that violates policy, and a scan whose output cannot establish a result. Later increments can cover exposed secrets and insecure configurations.

### 13.3. Contract Testing

The [HTTP contract pilot](examples/http-contract/) maps an OpenAPI response test to an imported scenario and demonstrates a missing-field regression between revisions.

The next increment would verify a second service that already uses an OpenAPI validator. Document how to map its check to an imported criterion, and verify that a passing response and an incompatible response produce revision-bound evidence in CI.

### 13.4. AI-Assisted Verification

Start with suggestions for acceptance criteria that lack linked tests. Show the criterion and proposed test or selector, and require explicit human approval before saving a mapping. Verify that dismissing a suggestion leaves project state intact and that approving a mapping still requires a test run before the criterion can be verified.

### 13.5. Continuous Verification

The [JavaScript templates](examples/downstream-js/) publish revision comparisons and evidence artifacts for GitHub pull requests and GitLab merge requests. Regression and recovery were verified in the GitHub pilot and a private local GitLab CE pilot.

The next increment would validate adoption in a project with an existing build and test workflow. Confirm that the template can run alongside that pipeline, retains evidence on failure, and distinguishes missing baseline evidence from a confirmed regression.

### 13.6. Verification History

`vt history` shows recorded attempts and manual reviews for one requirement. `vt report --base` summarizes evolution between two revisions and links outcomes to their evidence.

The next increment would summarize trends across several executions, including coverage, regressions, and recoveries. Verify the trend on a project that passes, regresses, and recovers across three revisions, with incomplete evidence shown explicitly.

### 13.7. Verification Badges

Generate SVG badges from VeriTrellis results in CI so projects can show verification status, the share of requirements verified, and the number of regressions when a baseline is available. Link each badge to the report for the revision it represents.

Show missing or incomplete evidence explicitly. Verify the badge output in a pilot that passes, regresses, and recovers across revisions, including a run without a comparison baseline.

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

The MVP includes recognition and file-based import of SpecTorque output and establishes extension contracts for Agent Braid and MCP. Agent Braid task import, MCP, HTML reporting, and AI assistance belong to later iterations in the release plan. The [current specifications](openspec/specs/) record capabilities delivered to date, including the read-only MCP server.

## 15. Project Acceptance Criteria

The initial release targets CA-001 through CA-012 and CA-015 through CA-017. CA-013 and CA-014 apply to the later integrations. These design criteria guide the roadmap. The corresponding [OpenSpec specifications](openspec/specs/) define current behavior.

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

The system works without AI services and without installed copies of SpecTorque or Agent Braid.

### CA-013. MCP

Claude Code, Codex, and OpenCode should be able to launch the local server over `stdio` and query the state shown by `vt status --format json` for the same project and local execution context. For Docker profiles, the server returns historical evidence and `vt status` checks whether it is current.

### CA-014. Integration

Given compatible Agent Braid task data, the adapter imports the data and links tasks to requirements while leaving source documents intact. CA-002 covers the import of SpecTorque output.

### CA-015. Manual Review

A pending manual criterion prevents `VERIFIED` even when all automated criteria pass. A satisfactory current manual review allows `VERIFIED` when the other criteria are satisfied and no blockers remain.

### CA-016. Distribution

On each supported target, in a clean environment without Go, Python, or Node.js, the published executable can run `vt scan` and `vt status` against an initialized example project.

### CA-017. Verification Across Languages

The workflow records individual pytest case evidence in a Python project and evidence from an authorized generic profile in at least one project in another language. Both workflows produce status and reports through the same engine.

## 16. Development Roadmap

The original rollout planned six phases for the MVP and a seventh for integrations. The [current OpenSpec specifications](openspec/specs/) track delivered behavior independently of this sequence.

### Phase 1 — Foundations

- Prepare the repository and write the four technical documents in Section 19 before implementation.
- Initialize OpenSpec and turn CA-002 into the first capability specification, with identifiable requirements and scenarios.
- Create the Go module and the `vt` executable in `cmd/vt`.
- Define the modular architecture and data models.
- Set up SQLite and implement TOML configuration.
- Define authorized profiles and isolation requirements.
- Add internal tests.

**Outcome**. Executable core.

### Phase 2 — Requirements Engine

- Recognize sources and import the formats in Section 2.4.
- Test representative artifacts from each source, including generic Markdown. Use VeriTrellis's import specification to test the OpenSpec importer end to end.
- Manage requirements, acceptance criteria, links, traceability, and status.

**Outcome**. Requirement and acceptance criterion management.

### Phase 3 — Verification Engine

- Define the runner interface and support pytest.
- Run authorized commands under the execution policy established in Phase 1.
- Normalize results and record automated and manual evidence.
- Enforce timeouts and secure execution controls.

**Outcome**. Execution and recording of real verification runs.

### Phase 4 — Git and Regressions

- Detect and compare revisions.
- Identify modified files and assess impact.
- Compare runs and detect regressions.

**Outcome**. Analysis of code changes.

### Phase 5 — Reporting

- Add project summaries, Markdown and JSON reports, verification history, and coverage metrics.

**Outcome**. Readable project audits.

### Phase 6 — Stabilization

- Run comprehensive tests, including security and regression checks.
- Write user documentation and real examples.
- Build, publish, and test installation of Windows, macOS, and Linux binaries.
- Publish version 0.1.0.

**Outcome**. An MVP usable by others.

### Phase 7 — Post-MVP Integrations

- Import tasks from Agent Braid through an adapter for documented formats.
- Provide a local read-only MCP server over `stdio`, reuse the same services as the CLI, and test with Claude Code, Codex, and OpenCode.
- Document interfaces and test interoperability using CA-013 and CA-014.
- Generate HTML reports from the same model as Markdown and JSON.

**Outcome**. Agent ecosystem integration and HTML export.

## 17. Out of Scope

VeriTrellis verifies, documents, and demonstrates the degree to which software meets its requirements. The following are outside its scope:

- Replacing SpecTorque, Agent Braid, or test frameworks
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

Develop VeriTrellis using its own requirements, acceptance criteria, tests, and evidence. The project should have:

- Modular architecture and static typing
- Strict input validation and centralized error handling
- Structured logging and database migrations
- Unit, integration, and end-to-end CLI tests
- API documentation and compatibility across versions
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
5. Check input formats and Agent Braid contracts against documentation or representative artifacts. Use interfaces that can be verified.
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

The foundational documentation consists of [architecture](docs/architecture.md), the [data model](docs/data-model.md), the [implementation plan](docs/implementation-plan.md), and [security](docs/security.md). Use these documents before beginning Phase 1, then follow the development sequence in Section 16.

**Success criterion**. A user can open a supported software project, initialize VeriTrellis, import requirements, link tests, run verifications, and produce a report grounded in evidence. The report shows which features satisfy their specifications, which fail, and which remain unproven.
