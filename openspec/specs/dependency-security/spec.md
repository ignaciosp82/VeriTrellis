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
- **THEN** it records `FAILED` evidence and the retained scanner report identifies the relevant dependency, installed version, advisory, and severity

#### Scenario: SEC-001-03 Report an incomplete scan

- **GIVEN** a scanner that cannot start, times out, or returns missing, invalid or inconsistent structured results
- **WHEN** vt verifies the mapped criterion
- **THEN** it records `ERROR` or `TIMEOUT` where an execution attempt occurred, reports the reason, and does not assign a passing outcome or a confirmed policy violation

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
