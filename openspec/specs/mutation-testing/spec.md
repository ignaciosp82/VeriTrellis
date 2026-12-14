# mutation-testing Specification

## Purpose

Classify how the HTTP contract test responds to controlled implementation mutations.

## Requirements

### Requirement: MUT-001 Classify HTTP contract mutation outcomes

The mutation pilot SHALL run the same contract test against the baseline and each controlled mutation in disposable copies, and distinguish detected mutations, surviving mutations, and execution errors in its report.

#### Scenario: MUT-001-01 Detect a missing required field and report a survivor

- **GIVEN** a passing baseline, a service mutation that removes a required field, and a mutation that changes the value of a field within the contract
- **WHEN** the pilot runs the unchanged OpenAPI check against both mutations
- **THEN** its report marks the missing field mutation `KILLED` and the conforming mutation `SURVIVED`, without changing the source checkout

#### Scenario: MUT-001-02 Keep execution errors out of detected mutations

- **GIVEN** a service mutation that prevents the test from obtaining an HTTP response, or a failing baseline
- **WHEN** the pilot evaluates the results
- **THEN** it reports the execution error separately and a failing baseline prevents classification of its mutations
