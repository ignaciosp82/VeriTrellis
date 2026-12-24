# dependency-security Specification

## Purpose

Distinguish confirmed dependency policy violations from incomplete scans in revision-bound evidence.

## Requirements

### Requirement: SEC-001 Verify a dependency policy using structured scanner results

VeriTrellis SHALL distinguish a completed dependency policy check from an incomplete scan when evaluating evidence for a mapped requirement.

#### Scenario: SEC-001-01 Accept a complete scan that satisfies policy

- **GIVEN** an approved dependency scan profile, a committed lockfile, a pinned maintained scanner with a versioned advisory source, and a completed scan with no findings that violate the configured severity policy
- **WHEN** vt verifies the mapped criterion
- **THEN** it records `PASSED` evidence for that revision

#### Scenario: SEC-001-02 Record a confirmed dependency policy violation

- **GIVEN** a completed scan with a finding that violates the configured severity policy
- **WHEN** vt verifies the mapped criterion
- **THEN** it records `FAILED` evidence that identifies the relevant dependency, installed version, advisory, and severity

#### Scenario: SEC-001-03 Report an incomplete scan

- **GIVEN** a scanner that cannot start, times out, or returns missing, invalid or inconsistent structured results
- **WHEN** vt verifies the mapped criterion
- **THEN** it records `ERROR` or `TIMEOUT` where an execution attempt occurred, keeps the reason with the evidence, and does not assign a passing outcome or a confirmed policy violation

### Requirement: SEC-002 Check VeriTrellis's own Go module for called vulnerabilities

VeriTrellis SHALL verify its own Go module against Go vulnerability advisories with a pinned govulncheck and a versioned advisory fixture, and SHALL distinguish a called vulnerability from an incomplete scan.

#### Scenario: SEC-002-01 Accept the module when no vulnerable function is called

- **GIVEN** a pinned govulncheck, an offline database built from committed Go advisories and VeriTrellis's `go.mod`
- **WHEN** self-verification runs the Go dependency policy
- **THEN** a completed symbol-level scan of the module with no called vulnerable function passes and its retained report lists the scanned modules

#### Scenario: SEC-002-02 Detect a called vulnerable function

- **GIVEN** a fixture module that calls a function affected by a committed advisory and a fixture that calls it at the fixed version
- **WHEN** the fixture check scans both
- **THEN** the affected one yields a violation that identifies the module, installed version, advisory, fixed version, vulnerable symbol and caller, the fixed one yields none, and a vulnerable module that is imported but not called is reported without a violation

#### Scenario: SEC-002-03 Reject an incomplete Go scan

- **GIVEN** a scan without a database, with an empty database, from another scanner version or scan level, or with findings that name an unknown advisory or an unscanned module version
- **WHEN** the result is normalized
- **THEN** it is an error with the reason, never a passing outcome or a confirmed violation

### Requirement: SEC-003 Read OSV-Scanner results natively

VeriTrellis SHALL judge an `osv-scanner` profile from the scanner's exit code and JSON report, apply the project's `security.minimum_severity`, and keep the normalized scan with the evidence.

#### Scenario: SEC-003-01 Apply the minimum severity

- **GIVEN** a coherent OSV-Scanner JSON report for the lockfile named by the selector
- **WHEN** VeriTrellis evaluates it with a minimum severity
- **THEN** it records `FAILED` if a finding's GitHub severity is at or above the minimum and `PASSED` otherwise, and keeps package, installed version, advisory and severity of every finding

#### Scenario: SEC-003-02 Reject an incoherent report

- **GIVEN** an exit code other than 0 or 1, output that is not a JSON report or is too large, a report for another or more than one lockfile, no listed packages, a package without name or version, a finding without advisory or without a GitHub severity of its own or of an alias, or an exit code that disagrees with the findings
- **WHEN** VeriTrellis evaluates the run
- **THEN** it records `ERROR` with the reason, including the scanner's last diagnostic line for an error exit, and no findings

#### Scenario: SEC-003-03 Configure the threshold

- **GIVEN** a project with or without `security.minimum_severity` and an `osv-scanner` profile
- **WHEN** VeriTrellis prepares the plan
- **THEN** the threshold defaults to `low`, an unknown value is rejected, the selector must be a relative lockfile path, and the threshold is part of the approval and execution context while plans of other formats keep their digests

#### Scenario: SEC-003-04 Show and carry the scan

- **GIVEN** `osv-scanner` evidence that passed, failed and errored
- **WHEN** the operator verifies, reads JSON, Markdown and HTML reports, and exports and imports the revision's evidence
- **THEN** each output shows the findings or the reason, the evidence is classified as `analysis`, imported evidence keeps the same scan, and import rejects a scan that contradicts its result

#### Scenario: SEC-003-05 Take the severity of a GitHub alias

- **GIVEN** a Go, Python or Rust advisory without a GitHub severity
- **WHEN** the report lists its GitHub alias for the same package
- **THEN** the finding takes the severity of the alias

### Requirement: SEC-004 Bind scanner results to the selected lockfile and policy

VeriTrellis SHALL match the exact lockfile within the execution root and retain the severity policy when resolving portable evidence.

#### Scenario: SEC-004-01 Match only the selected path

- **WHEN** a local or Docker report names a different path with the same suffix
- **THEN** the result is ERROR and exact paths including Windows separators are recognized

#### Scenario: SEC-004-02 Preserve portable severity

- **WHEN** the scanner executable is unavailable on the importing machine
- **THEN** a portable result remains current under the same policy and a changed threshold invalidates it

### Requirement: SEC-005 Evaluate Go vulnerability evidence natively

VeriTrellis SHALL evaluate govulncheck source scans at symbol level for the selected Go module, independently of OSV severity.

#### Scenario: SEC-005-01 Classify reachability

- **WHEN** a complete scan reports called symbols or only affected modules and packages
- **THEN** distinct called symbols fail the policy with advisory, installed version, available fix and caller, while uncalled advisories remain informational

#### Scenario: SEC-005-02 Reject incomplete evidence

- **WHEN** scanner execution fails, times out or returns malformed, oversized, mismatched or incomplete results
- **THEN** evidence records ERROR or TIMEOUT with a reason and no confirmed findings

#### Scenario: SEC-005-03 Carry analysis through reports and bundles

- **WHEN** native evidence is reported and transferred
- **THEN** JSON, Markdown and HTML show the analysis with database timestamp and findings or error, and signed import preserves valid evidence and rejects inconsistent outcomes

#### Scenario: SEC-005-04 Scan the current module

- **WHEN** self-verification runs
- **THEN** the pinned scanner checks VeriTrellis against the public Go database and passing evidence requires no called vulnerabilities, independently of the offline fixtures
