## ADDED Requirements

### Requirement: GAT-002 Evaluate regression completeness across scope changes

The CLI SHALL use the release scope proof when evaluating maximum regressions.

#### Scenario: GAT-002-01 Accept proven changes

- **WHEN** new criteria pass with stable IDs absent from the exact base import or revised criteria pass on both revisions with the original plan reconstructed and all other checks comparable
- **THEN** the zero-regression gate passes and raw report evolution remains available

#### Scenario: GAT-002-02 Preserve uncertainty

- **WHEN** a check lacks required evidence, the base scope needed for proof is unknown, execution context drifts or a criterion disappears
- **THEN** the regression gate remains indeterminate unless a confirmed violation fails the gate

#### Scenario: GAT-002-03 Preserve failures

- **WHEN** a confirmed regression or another unwaived policy violation coexists with scope changes or gaps
- **THEN** the decision remains failed
