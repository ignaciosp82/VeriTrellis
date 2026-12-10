## ADDED Requirements

### Requirement: IMP-014 Import SpecTorque generated specifications

VeriTrellis SHALL discover configured SpecTorque generated specifications and embedded copies in content-bearing CLI exports.

#### Scenario: IMP-014-01 Import a generated specification

- **GIVEN** a SpecTorque CLI export carrying a generated specification with identified requirements and acceptance criteria
- **WHEN** the operator scans and applies the import
- **THEN** the CLI records source-qualified identifiers and original locations, omits non-spec artifacts, and does not duplicate an identical configured Markdown source

#### Scenario: IMP-014-02 Reject analysis without specification text

- **GIVEN** a SpecTorque analysis report whose artifacts have no embedded specification content
- **WHEN** the operator applies an import
- **THEN** the CLI reports the missing content and leaves the existing requirements unchanged
