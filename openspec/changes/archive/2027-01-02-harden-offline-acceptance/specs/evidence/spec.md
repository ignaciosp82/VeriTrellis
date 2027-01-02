## MODIFIED Requirements

### Requirement: EVD-046 Diagnose and audit history security

The CLI SHALL distinguish observed, unknown and unsupported security controls. Shared providers SHALL record structured decisions without secrets and fail closed on mandatory audit failure.

#### Scenario: EVD-046-01 Security report

- **WHEN** an operator runs vt history doctor --security
- **THEN** report read-only observations separately from unknown and unsupported protections
- **AND** the usage message for vt history without arguments lists the security command

#### Scenario: EVD-046-02 Audit decisions

- **WHEN** access, publication, verification or administration is authorized or rejected
- **THEN** record a bounded structured event without credentials or raw error text and deny operations when mandatory recording fails

#### Scenario: EVD-046-03 Reject ambiguous runs

- **WHEN** a binary run key aliases a text run
- **THEN** fail diagnostics without returning misleading counts
