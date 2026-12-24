## MODIFIED Requirements

### Requirement: EXE-013 Group pytest and JUnit XML checks

VeriTrellis SHALL combine compatible checks of opted-in pytest and JUnit XML profiles in approved full and changed batches, and SHALL record each approved case from its own result in the shared report.

#### Scenario: EXE-013-01 Group only what one process can run

- **GIVEN** pytest nodes and JUnit XML cases of reusable profiles with and without grouping
- **WHEN** planning a batch
- **THEN** nodes of one file and cases of one report command share a bounded process with an unchanged execution context, different files, commands, contexts, custom profiles and oversized nodes stay separate, and an option for another runner is rejected

#### Scenario: EXE-013-02 Attribute pytest results to exact nodes

- **GIVEN** a grouped file with passing, failing, skipped and parameterized nodes, fixture errors and missing nodes
- **WHEN** the process ends
- **THEN** only the approved nodes run, each gets its own outcome, a missing or duplicate node is an `ERROR` of its own, and a collection error, an interruption, an invalid report, a shared cleanup error or an exit status that no node explains leaves no node `PASSED`

#### Scenario: EXE-013-03 Attribute JUnit XML results to exact cases

- **GIVEN** reports with passing, failing, erroring, skipped, flaky, duplicate and missing cases, and with failed cases that no check selected
- **WHEN** VeriTrellis reads them for a group
- **THEN** each approved `classname::name` gets its own outcome with its failure kind, ambiguous or flaky cases are an `ERROR`, other cases create no result, a failed case outside the group leaves no case `PASSED`, and absent or unsafe reports or an exit status that contradicts them leave every case an `ERROR`

#### Scenario: EXE-013-04 Record both runners in one batch

- **GIVEN** an approved batch with a pytest group and a JUnit XML group
- **WHEN** the operator runs it with mixed results, without a report and past its timeout
- **THEN** each group starts one process and every mapping gets its own evidence, with `TIMEOUT` for each check of a group that exceeds its limit

#### Scenario: EXE-013-05 Group checks inside a container

- **GIVEN** grouped checks in Docker mode
- **WHEN** the shared command runs in the constrained container
- **THEN** one container returns the report and each check gets the result of its own case
