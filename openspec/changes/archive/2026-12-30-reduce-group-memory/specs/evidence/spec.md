## ADDED Requirements

### Requirement: EVD-029 Preserve grouped evidence attribution

The storage engine SHALL preserve each evidence link and the existing commit boundary during grouped verification.

#### Scenario: EVD-029-01 Validate grouped records

- **WHEN** a grouped verification is persisted and reconstructed
- **THEN** each recorded case keeps its individual evidence and a mismatched result link is rejected
