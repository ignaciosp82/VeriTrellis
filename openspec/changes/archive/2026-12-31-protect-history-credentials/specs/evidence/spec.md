## ADDED Requirements

### Requirement: EVD-041 Protect history credentials

Signing SHALL accept environment references without echoing credentials. Shared providers SHALL resolve protected references through native credential chains inside trusted adapters, prefer short-lived identities and keep credentials out of tracked files, argv and diagnostics.

#### Scenario: EVD-041-01 Restrict subprocess inheritance

- **WHEN** local Git settings are discovered with credentials and tracing in the parent environment
- **THEN** exclude credential and trace variables from the child

#### Scenario: EVD-041-02 Protect signing operations

- **WHEN** a signed export succeeds or credential lookup or parsing fails
- **THEN** exclude credential values from output, errors, history JSON, stored evidence and bundle entries
