## ADDED Requirements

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
