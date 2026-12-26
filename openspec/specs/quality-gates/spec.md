# quality-gates Specification

## Purpose

Evaluate reviewed acceptance thresholds using recorded verification evidence.

## Requirements

### Requirement: GAT-001 Evaluate versioned quality policies

The CLI SHALL evaluate a TOML policy over current report evidence and emit rule thresholds, observations and a decision in text or JSON without modifying evidence.

#### Scenario: GAT-001-01 Accept exact thresholds

- **WHEN** the verified percentage equals the minimum and regressions equal the maximum
- **THEN** the decision is PASSED with exit 0

#### Scenario: GAT-001-02 Reject violations

- **WHEN** an unwaived threshold is violated
- **THEN** the decision is FAILED with exit 1 even if another metric is unavailable

#### Scenario: GAT-001-03 Require evidence

- **WHEN** a required metric lacks evidence or an explicit regression base and no unwaived violation is confirmed
- **THEN** the decision is INDETERMINATE with exit 2

#### Scenario: GAT-001-04 Audit temporary exceptions

- **WHEN** a rule has a dated exception with an owner and reason
- **THEN** only a confirmed violation before expiry can be waived and the output retains the original result and exception details

#### Scenario: GAT-001-05 Match gate output and process status

- **GIVEN** a policy requiring full verification and zero regressions against a passing base
- **WHEN** the CLI evaluates missing, passing and regressed evidence
- **THEN** text and JSON agree on the rules and decisions and process exit codes are 2, 0 and 1 respectively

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
