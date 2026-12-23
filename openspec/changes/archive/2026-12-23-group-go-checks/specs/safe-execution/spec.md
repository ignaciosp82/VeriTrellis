## ADDED Requirements

### Requirement: EXE-011 Approve bounded Go package runs

VeriTrellis SHALL combine compatible opted-in Go checks in approved full and changed batches only when results can be identified per case.

#### Scenario: EXE-011-01 Partition and bound exact selections

- **GIVEN** Go plans on different packages, revisions, executables, flags, environments, timeouts or isolation settings
- **WHEN** planning a batch
- **THEN** only compatible top-level selectors share a bounded escaped filter, and custom commands, subtest selectors and unsafe or oversized selections remain separate

#### Scenario: EXE-011-02 Preview and approve the selected group

- **GIVEN** compatible checks in a full or changed selection
- **WHEN** the operator previews and approves the batch
- **THEN** text and JSON show the selected cases and actual command, isolation can be requested, and a different selection or execution context invalidates approval before launch

#### Scenario: EXE-011-03 Execute with individual evidence

- **GIVEN** a revalidated local or Docker Go group
- **WHEN** the approved command completes
- **THEN** the engine launches once and records each mapping atomically with its own case outcome and gives no passing credit to missing or ambiguous output
