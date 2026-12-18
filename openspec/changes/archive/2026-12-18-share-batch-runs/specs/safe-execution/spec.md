## MODIFIED Requirements

### Requirement: EXE-007 Verify all configured automated checks

VeriTrellis SHALL preview and execute all criterion checks with configured profiles through an explicitly approved batch, and SHALL run each distinct check command of the batch once while recording evidence for every criterion.

#### Scenario: EXE-007-01 Preview a full batch

- **GIVEN** imported criteria with automated, manual and missing mappings
- **WHEN** an operator previews all checks
- **THEN** the CLI lists selected checks and exclusions without recording evidence

#### Scenario: EXE-007-02 Execute an approved batch

- **GIVEN** a preview of a full batch
- **WHEN** the operator approves that unchanged plan
- **THEN** VeriTrellis records each result and returns a failing exit status if a check fails

#### Scenario: EXE-007-03 Run a shared check command once per batch

- **GIVEN** an approved batch where several criteria map to the same passing profile and several to the same failing profile
- **WHEN** the operator executes the batch twice
- **THEN** each distinct command runs once per batch, every criterion gets its own evidence record with the shared outcome, and the output reports the distinct runs
