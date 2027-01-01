## ADDED Requirements

### Requirement: EVD-047 Separate execution and atomic evidence recording

Batch execution SHALL reject checks outside the selected batch before launch. The recorder SHALL publish per-check evidence and history in one transaction without retrying commands.

#### Scenario: EVD-047-01 Validate selection before dispatch

- **WHEN** a caller supplies a plan outside the batch or changes its group
- **THEN** block the call before running a command or writing evidence

#### Scenario: EVD-047-02 Preserve evidence attribution

- **WHEN** grouped and isolated checks exercise the same selectors
- **THEN** preserve per-check evidence and status and roll back both projections on publication failure
