## MODIFIED Requirements

### Requirement: EXE-007 Verify all configured automated checks

VeriTrellis SHALL preview and execute all criterion checks with configured profiles through an explicitly approved batch, and SHALL run each distinct check command of the batch once while recording evidence for every criterion.

#### Scenario: EXE-007-04 Check and record a shared run together

- **GIVEN** an approved batch where several criteria share a check command and one of them changes after approval
- **WHEN** the operator executes the batch
- **THEN** VeriTrellis prepares every plan of the shared run again before its command starts, starts no command and records nothing when any of them changed, and otherwise runs the command once and records every plan of the run together with the same context as a single check
