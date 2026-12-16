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
