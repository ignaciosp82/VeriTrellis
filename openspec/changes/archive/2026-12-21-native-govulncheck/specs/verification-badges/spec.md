## MODIFIED Requirements

### Requirement: BDG-002 Show dependency security

The CLI SHALL summarize the current dependency scans of the revision in a security badge, counting each OSV lockfile and govulncheck module once.

#### Scenario: BDG-002-01 Classify the scanned lockfiles

- **GIVEN** lockfiles with compliant, violating, broken, stale or missing scans, some mapped to several criteria
- **WHEN** the report summarizes the dependency scans
- **THEN** each lockfile counts once with its worst state, and the badge is red with the number of violations if any current scan fails the threshold, green only when every lockfile has a current complete passing scan, and grey otherwise

#### Scenario: BDG-002-02 Follow recorded scan evidence

- **GIVEN** a project that records OSV-Scanner evidence for several lockfiles across revisions
- **WHEN** the caller exports badges after each verification
- **THEN** the security badge and the JSON report agree on violations, incomplete scans and compliance, and the badge shows unavailable when the project has no scan evidence

#### Scenario: BDG-002-03 Include Go modules

- **WHEN** Go modules are scanned alone or alongside OSV lockfiles
- **THEN** the badge reflects their combined worst state and the report counts modules separately from lockfiles
