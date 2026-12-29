## ADDED Requirements

### Requirement: CI-014 Compare SQLite storage layouts

The opt-in history experiment SHALL compare identical logical data on temporary databases and record time, memory and storage costs.

#### Scenario: CI-014-01 Reject invalid layout comparisons

- **WHEN** a candidate violates database integrity or changes history
- **THEN** the comparison fails before reporting performance results
