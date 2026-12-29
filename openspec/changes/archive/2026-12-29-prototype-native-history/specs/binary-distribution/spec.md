## ADDED Requirements

### Requirement: DST-006 Exclude experimental layouts

Release packages SHALL initialize production databases regardless of ambient build tags.

#### Scenario: DST-006-01 Verify the packaged schema

- **WHEN** an experimental storage tag is present in Go build flags
- **THEN** packaging overrides it and checks the production database identity and version
