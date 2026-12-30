## ADDED Requirements

### Requirement: EVD-033 Distinguish history performance workloads

History measurements SHALL distinguish single-requirement history (target under 250 ms), interactive summaries of 100 runs (under 500 ms), and full validation of 100 snapshots containing 200,000 outcomes (under 3 seconds, ideally under 2 seconds) on a million-outcome fixture.

#### Scenario: EVD-033-01 Preserve complete replay

- **WHEN** a benchmark reports complete reconstruction
- **THEN** it checks every run and its evidence attribution, reports first and repeated timings separately and never substitutes a summary
