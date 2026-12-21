## ADDED Requirements

### Requirement: SEC-004 Bind scanner results to the selected lockfile and policy

VeriTrellis SHALL match the exact lockfile within the execution root and retain the severity policy when resolving portable evidence.

#### Scenario: SEC-004-01 Match only the selected path

- **WHEN** a local or Docker report names a different path with the same suffix
- **THEN** the result is ERROR and exact paths including Windows separators are recognized

#### Scenario: SEC-004-02 Preserve portable severity

- **WHEN** the scanner executable is unavailable on the importing machine
- **THEN** a portable result remains current under the same policy and a changed threshold invalidates it
