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
