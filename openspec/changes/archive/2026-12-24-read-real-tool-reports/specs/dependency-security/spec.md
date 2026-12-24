## MODIFIED Requirements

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
