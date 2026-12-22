# mutation-testing Specification

## Purpose

Measure whether tests detect changes to the implementation, through controlled mutations of the HTTP contract pilot and reports of external mutation testing tools.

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

### Requirement: MUT-002 Judge external mutation reports

VeriTrellis SHALL judge a `mutation-json` profile from the mutation testing report written during its approved execution, compare killed divided by killed plus survived with the project's `mutation.minimum_score`, and keep the tool version, the counts and the mutants that were not killed with the evidence.

#### Scenario: MUT-002-01 Score a complete report

- **GIVEN** reports from StrykerJS and reports with timeouts, compile errors, ignored, uncovered, pending and runtime error mutants
- **WHEN** VeriTrellis evaluates them with the minimum score and the process exit status
- **THEN** every status is counted separately, the score uses only killed and survived mutants, a score below the minimum fails, and a run with pending or runtime error mutants, an unknown score or a disagreeing exit status is an error even when every scored mutant was killed

#### Scenario: MUT-002-02 Give no credit to missing or unrelated reports

- **GIVEN** no report, several reports, a malformed or oversized report, an unknown schema version or status, or a report that covers files outside the selector or the checkout
- **WHEN** VeriTrellis evaluates the run
- **THEN** it records an error with the reason and no score

#### Scenario: MUT-002-03 Carry the report through evidence

- **GIVEN** approved `mutation-json` profiles that pass, fail and write no report
- **WHEN** the operator verifies them, reads the reports and imports a signed bundle in another clone
- **THEN** the command output, JSON, Markdown and HTML show the score and surviving mutants, the imported summary is identical, a changed minimum score needs a new approval, and a profile without a minimum score is blocked

#### Scenario: MUT-002-04 Keep bounded and consistent summaries

- **GIVEN** a report with more unkilled mutants than the stored limit, summaries that contradict their counts or result, and evidence recorded before the report existed
- **WHEN** VeriTrellis stores, imports or reads them
- **THEN** the counts stay exact and state how many mutants are omitted, contradictory summaries are rejected, and older evidence reads without a mutation report
