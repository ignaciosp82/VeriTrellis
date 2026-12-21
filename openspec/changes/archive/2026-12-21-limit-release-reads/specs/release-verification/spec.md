## MODIFIED Requirements

### Requirement: REL-001 Assess release candidates

The CLI SHALL assess a checked-out release candidate against a previous release from recorded evidence, resolving both revisions to commits and reporting scope, verified counts, regressions, failures, missing evidence, the quality gate decision and links to the supporting evidence, without running, publishing or signing anything.

#### Scenario: REL-001-05 Read only the evidence of the two revisions

- **GIVEN** a base and a candidate with automated and manual evidence, and other evidence recorded at unrelated revisions before and after them
- **WHEN** the caller verifies the candidate
- **THEN** vt reads only the evidence recorded at the base and the candidate, and the assessment and exit code equal those without the unrelated evidence
