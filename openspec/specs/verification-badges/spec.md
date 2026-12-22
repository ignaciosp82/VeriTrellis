# verification-badges Specification

## Purpose

Publish compact verification results with links to the revision report so readers can check status, coverage, regressions and quality decisions.

## Requirements

### Requirement: BDG-001 Publish verification badges

The CLI SHALL export aggregate results from recorded evidence without running checks.

#### Scenario: BDG-001-01 Render safe portable badges

- **WHEN** the caller requests SVG and Shields endpoint JSON with a report URL
- **THEN** labels and values agree, SVG text is escaped, Markdown links to the report and existing files are protected

#### Scenario: BDG-001-02 Represent uncertainty

- **WHEN** the scope is empty or comparison evidence is incomplete
- **THEN** unavailable metrics use a grey state and confirmed failures remain visible

#### Scenario: BDG-001-03 Reflect pilot transitions

- **WHEN** the JavaScript pilot passes, regresses and recovers
- **THEN** the badges agree with the revision report and requested quality policy at each step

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

### Requirement: BDG-003 Reflect proven scope changes

The regression and gate badges SHALL apply the same completeness rules as vt gate.

#### Scenario: BDG-003-01 Display the policy result

- **WHEN** badge export compares proven additions and revisions, unresolved checks or confirmed regressions
- **THEN** complete passing comparisons show green zero and passed, unresolved comparisons stay grey and confirmed failures stay red

### Requirement: BDG-004 Show the mutation score

The CLI SHALL summarize the current mutation reports of the revision in a mutation badge, counting each mutated file or directory once.

#### Scenario: BDG-004-01 Classify the mutated targets

- **GIVEN** targets with passing, failing, inconclusive, stale or missing mutation reports, some mapped to several criteria
- **WHEN** the report summarizes them
- **THEN** each target counts once with its worst state, and the badge is red with the score if any current report is below the minimum, green with the score only when every target has a current passing report, and grey otherwise

#### Scenario: BDG-004-02 Follow recorded mutation evidence

- **GIVEN** a project that records mutation reports for several targets across revisions
- **WHEN** the caller exports badges after each verification
- **THEN** the mutation badge and the JSON report agree on the score, and reports of an earlier revision do not count
