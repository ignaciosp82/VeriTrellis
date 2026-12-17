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
