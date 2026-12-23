## ADDED Requirements

### Requirement: EXE-010 Resolve mapped selectors deterministically

VeriTrellis SHALL resolve mapped selectors against opt-in reusable runner scopes, preserving explicit bindings and requiring an unambiguous selection before approval.

#### Scenario: EXE-010-01 Resolve the same check in every preview

- **GIVEN** a mapped selector covered by one compatible reusable profile in a mixed project
- **WHEN** a single, full or affected check is previewed
- **THEN** each preview identifies the same concrete profile, selector and argument vector and approved evidence remains attributable to that check

#### Scenario: EXE-010-02 Resolve overlapping scopes explicitly

- **GIVEN** multiple compatible groups for a selector
- **WHEN** the user previews that check without a choice
- **THEN** the preview blocks approval and lists sorted candidates and remediation, an explicit single choice selects one runner and existing named bindings take precedence in batches

#### Scenario: EXE-010-03 Diagnose invalid and unsupported selectors

- **GIVEN** an unsafe or malformed selector within a runner scope or an unsupported selector outside configured scopes
- **WHEN** planning checks
- **THEN** invalid matches block affected plans without executing and unsupported selectors remain visible with guidance and no generated command
