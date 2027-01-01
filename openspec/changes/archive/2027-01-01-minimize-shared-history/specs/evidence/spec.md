## ADDED Requirements

### Requirement: EVD-045 Minimize shared history

Shared history SHALL allowlist fields, keep excluded data private, normalize artifact paths and require explicit artifact policy. Public summaries SHALL require independent approval.

#### Scenario: EVD-045-01 Private and public projections

- **WHEN** private results contain secrets, personal details or vulnerability findings
- **THEN** exclude them from shared records and expose only separately approved aggregate counts publicly

#### Scenario: EVD-045-02 Artifact approval

- **WHEN** an artifact is requested
- **THEN** require a safe normalized path and exact project, digest and size approval

#### Scenario: EVD-045-03 Private diagnostics

- **WHEN** a ZIP with unexpected metadata is rejected
- **THEN** omit untrusted names from diagnostics and close the archive
