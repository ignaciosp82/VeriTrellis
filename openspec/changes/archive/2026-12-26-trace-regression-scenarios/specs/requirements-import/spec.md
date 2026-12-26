## MODIFIED Requirements

### Requirement: IMP-003 Review imports before writing

The importer SHALL present proposed additions, updates, and identifier conflicts before applying changes.

#### Scenario: IMP-003-01 Cancel an import

- **GIVEN** a preview containing proposed additions
- **WHEN** the user declines confirmation
- **THEN** no proposed requirement is stored

#### Scenario: IMP-003-02 Reimport an unchanged source

- **GIVEN** an artifact already imported successfully
- **WHEN** the user repeats the confirmed import
- **THEN** existing identities are preserved and no duplicate is created

#### Scenario: IMP-003-03 Report conflicting identifiers

- **GIVEN** two sources claiming the same external ID for different requirements
- **WHEN** the user previews the import
- **THEN** the conflict is visible before any write and the existing record has not been overwritten

#### Scenario: IMP-003-04 Move a requirement to another file

- **GIVEN** an imported requirement with evidence whose ID left its file and appears in another one, with one criterion fewer
- **WHEN** the user previews and applies the import
- **THEN** the preview shows the move with its previous source, the requirement and its remaining criteria keep their identities and evidence, and the missing criterion is retired

#### Scenario: IMP-003-05 Reject an ambiguous reimport atomically

- **GIVEN** a previously imported OpenSpec or Spec Kit document
- **WHEN** an unnamed OpenSpec scenario or duplicate identifiers make the import ambiguous
- **THEN** preview and apply identify the conflict, stored IDs and states stay unchanged, and restoring the original yields an unchanged plan
