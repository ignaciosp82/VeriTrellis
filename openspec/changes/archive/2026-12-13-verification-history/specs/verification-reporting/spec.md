## ADDED Requirements

### Requirement: RPT-003 Query requirement verification history

`vt history [--format text|json] <requirement-id>` SHALL present the requirement's recorded verification evidence as a deterministic, oldest-first timeline without modifying verification state.

#### Scenario: RPT-003-01 Follow check outcomes across attempts

- **GIVEN** an imported requirement with passing, failing, and recovered automated check attempts across revisions and retries, and recorded manual reviews
- **WHEN** the operator queries its history in text and JSON
- **THEN** both formats show each evidence ID, criterion, kind, timestamp, revision, result, check profile and selector or reviewer, and the previous recorded result for the same check or manual criterion even if current mappings have changed

#### Scenario: RPT-003-02 Query a requirement before verification

- **GIVEN** an imported requirement without evidence
- **WHEN** the operator queries its verification history
- **THEN** the command succeeds and reports an empty history, and querying an unknown requirement produces an error
