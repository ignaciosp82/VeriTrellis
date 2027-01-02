# Requirements Import

## Purpose

Discover and import project requirements from local artifacts (CA-002, CA-012).

## Requirements

### Requirement: IMP-001 Recognize supported sources

The scanner SHALL identify supported source formats and report importable requirements.

#### Scenario: IMP-001-01 Recognize each supported format

- **GIVEN** a representative artifact for each of Spec Kit, Spec Kitty, OpenSpec, Kiro, BMAD, ZeeSpec, SpecTorque output, generic Markdown, and VeriTrellis structured input
- **WHEN** the user runs `vt scan` against each fixture
- **THEN** the corresponding format and importable requirements are reported

#### Scenario: IMP-001-02 Resolve ambiguous detection

- **GIVEN** a Markdown artifact matching more than one importer
- **WHEN** the user scans and then explicitly selects an importer
- **THEN** the scan reports ambiguity and the import preview uses the selected importer

#### Scenario: IMP-001-03 Fall back to generic Markdown

- **GIVEN** a Markdown artifact in an unsupported provider format
- **WHEN** the user explicitly selects generic Markdown
- **THEN** the preview lists the requirements it can identify using the generic format

### Requirement: IMP-002 Preserve source data

The importer SHALL preserve source references, external identifiers, and acceptance criteria when present, without modifying source artifacts.

#### Scenario: IMP-002-01 Import an OpenSpec scenario

- **GIVEN** an OpenSpec capability with an identified requirement and scenario
- **WHEN** the user confirms the import
- **THEN** the requirement and imported criterion retain their identifiers and source references, and the original file is byte-for-byte unchanged

#### Scenario: IMP-002-02 Ignore marked examples

- **GIVEN** a Markdown file containing an example between `<!-- veritrellis:ignore -->` and `<!-- veritrellis:resume -->` followed by a real requirement
- **WHEN** the user imports the file
- **THEN** the real requirement is imported and the marked example is excluded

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

### Requirement: IMP-004 Operate without source tools

The scanner and importer SHALL work on local artifacts without running or installing the tools that produced them.

#### Scenario: IMP-004-01 Import offline

- **GIVEN** a supported local artifact and an environment with neither network access nor the source tool installed
- **WHEN** the user scans and imports the artifact
- **THEN** both operations complete using local files
- **AND** the offline acceptance replay works as an unprivileged container user even when the host uses umask 077 and an owner-only executable

### Requirement: IMP-005 Discover current OpenSpec capabilities

VeriTrellis SHALL discover current OpenSpec capability documents under `openspec/specs/`.

#### Scenario: IMP-005-01 Scan current capability specs

- **GIVEN** a capability spec under `openspec/specs/` and a proposal under `openspec/changes/`
- **WHEN** the user runs `vt scan`
- **THEN** the CLI lists the current capability's importable requirements and scenarios as OpenSpec and excludes the proposal

### Requirement: IMP-006 Apply a reviewed OpenSpec import

`vt requirements import` SHALL preview the OpenSpec import plan and require `--apply` to persist it.

#### Scenario: IMP-006-01 Apply an explicit import

- **GIVEN** an initialized project with an importable OpenSpec requirement and scenario
- **WHEN** the user runs `vt requirements import` followed by `vt requirements import --apply`
- **THEN** the first command reports the plan without storing the requirement, and the second reports the plan and stores the requirement and criterion

### Requirement: IMP-007 Import identified requirements from generic Markdown

VeriTrellis SHALL discover configured Markdown sources and import identified requirement headings and acceptance criteria with their original IDs and source locations.

#### Scenario: IMP-007-01 Import a configured Markdown document

- **GIVEN** a project-relative Markdown pattern matching a document with a requirement heading and an identified criterion
- **WHEN** the user scans and applies the import
- **THEN** the CLI identifies the Markdown source and stores the original requirement and criterion IDs and source locations

#### Scenario: IMP-007-02 Keep OpenSpec interpretation on overlapping paths

- **GIVEN** a configured Markdown pattern matching a current OpenSpec capability
- **WHEN** the user runs `vt scan`
- **THEN** the capability is interpreted as OpenSpec and each requirement is reported once

### Requirement: IMP-008 Import versioned VeriTrellis YAML

VeriTrellis SHALL discover configured native YAML documents and import requirements and criteria from a supported schema version.

#### Scenario: IMP-008-01 Import a native requirement and criterion

- **GIVEN** a configured `.vt.yaml` or `.vt.yml` file with format `veritrellis`, schema version 1, and an identified requirement and criterion
- **WHEN** the user scans and applies the import
- **THEN** the CLI identifies the native format and stores the original IDs, titles, descriptions, and source locations

#### Scenario: IMP-008-02 Reject an unsupported schema version

- **GIVEN** a configured native YAML file with an unsupported schema version
- **WHEN** the user attempts to import requirements
- **THEN** the CLI reports the file and version and stores no changes from that import

### Requirement: IMP-009 Import Spec Kit feature specifications

VeriTrellis SHALL discover configured Spec Kit specifications and retain functional requirements, story acceptance scenarios and feature success criteria.

#### Scenario: IMP-009-01 Import two Spec Kit features

- **GIVEN** two configured Spec Kit feature documents that reuse a functional requirement ID and include story acceptance scenarios
- **WHEN** the operator scans and applies the import
- **THEN** both features are recognized as Spec Kit, their functional requirements keep distinct source-qualified references, and each scenario remains associated with its original story

#### Scenario: IMP-009-02 Read items that authors regroup or insert

- **GIVEN** functional requirements under extra headings, with IDs such as `FR-001a` or a dash instead of a colon, and a story title after a colon
- **WHEN** VeriTrellis imports the document
- **THEN** every functional requirement and the story with its scenarios are imported

### Requirement: IMP-010 Import Spec Kitty mission specifications

VeriTrellis SHALL recognize configured Spec Kitty mission specs and retain the source identifiers and locations of their requirements and scenarios.

#### Scenario: IMP-010-01 Import current, numbered and legacy Spec Kitty missions

- **GIVEN** configured Spec Kitty mission specs using the current nested requirement tables, numbered tables and legacy story layouts
- **WHEN** the operator scans and applies the import
- **THEN** the CLI identifies all as Spec Kitty, preserves their requirements, stories, scenarios and success criteria, and distinguishes repeated requirement IDs by source

### Requirement: IMP-011 Import Kiro feature and bugfix specifications

VeriTrellis SHALL recognize configured Kiro feature and bugfix specs and preserve their verifiable criteria and source locations.

#### Scenario: IMP-011-01 Import feature and bugfix criteria

- **GIVEN** configured Kiro feature requirements and a bugfix document describing current, expected and unchanged behavior
- **WHEN** the operator scans and applies the import
- **THEN** the CLI identifies both sources as Kiro, preserves feature and bugfix criteria with their source references, and excludes the defective behavior from conformity

### Requirement: IMP-012 Import BMAD requirements and story criteria

VeriTrellis SHALL discover configured BMAD planning and story documents and retain identified requirements, story acceptance criteria, and source references.

#### Scenario: IMP-012-01 Import a BMAD planning document and story

- **GIVEN** configured BMAD planning documents and stories with identified requirements and acceptance criteria
- **WHEN** the operator scans and applies the import
- **THEN** the CLI identifies the sources as BMAD, keeps their requirements and criteria attached to the appropriate source, and preserves their source lines

### Requirement: IMP-013 Import ZeeSpec dimension descriptions

VeriTrellis SHALL discover configured ZeeSpec dimension files and recognized CLI exports, preserving authored descriptions, explicit criteria and original locations.

#### Scenario: IMP-013-01 Import ZeeSpec source and export

- **GIVEN** filled ZeeSpec dimensions, a scaffold placeholder and a combined export repeating one dimension
- **WHEN** the operator scans and applies the import
- **THEN** the CLI preserves authored dimensions and explicit criteria, keeps each repeated dimension once, and excludes scaffold examples and generated agent instructions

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

### Requirement: IMP-015 Select a requirement importer explicitly

VeriTrellis SHALL allow a project to persist an explicit importer for its configured sources and reuse it when checking imported requirements against their source.

#### Scenario: IMP-015-01 Override automatic recognition

- **GIVEN** a document readable by more than one importer
- **WHEN** the project explicitly selects an importer
- **THEN** discovery and import use that importer and verification validates the imported criteria against the same interpretation

#### Scenario: IMP-015-02 Reject incompatible sources

- **GIVEN** an explicit importer and an incompatible configured document
- **WHEN** the operator imports requirements
- **THEN** the CLI reports the source and importer and applies no changes

#### Scenario: IMP-015-03 Retain automatic recognition

- **GIVEN** a project with no explicit importer
- **WHEN** the operator scans or imports requirements
- **THEN** the existing automatic recognition rules apply

### Requirement: IMP-016 Respect imported document structure

Importers SHALL preserve source context and explicit associations.

#### Scenario: IMP-016-01 Scope OpenSpec scenarios

- **WHEN** a UTF-8 document with a BOM contains a commented scenario and a sibling notes section
- **THEN** only the visible scenario within the requirement is attached

#### Scenario: IMP-016-02 Retain Spec Kitty table fields

- **WHEN** a requirement table includes a threshold and status
- **THEN** the description retains both named values and the original requirement ID

#### Scenario: IMP-016-03 Ignore a byte order mark

- **WHEN** a Spec Kit, ZeeSpec, BMAD or OpenSpec document starts with a UTF-8 byte order mark
- **THEN** the importer recognizes it and reads the same requirements as without the mark

#### Scenario: IMP-016-04 Keep grouped subsections in place

- **WHEN** Spec Kit success criteria or SpecTorque acceptance criteria are grouped under subheadings
- **THEN** the outcomes remain under one requirement and subheadings, notes and tables are not imported as criteria

#### Scenario: IMP-016-05 Tell inline code from a code block
- **GIVEN** a line that starts with inline code between triple backticks
- **WHEN** VeriTrellis imports the document
- **THEN** the requirements and scenarios after that line are imported

#### Scenario: IMP-016-06 Read every heading that OpenSpec accepts

- **GIVEN** an OpenSpec document whose headings use other letter case, tabs, closing hashes, skipped heading levels or no `Requirement:` and `Scenario:` labels
- **WHEN** VeriTrellis imports it
- **THEN** it imports the same requirements and scenarios as OpenSpec, and reports a conflict for a label without a name

#### Scenario: IMP-016-07 Preserve OpenSpec structure across examples and line endings

- **GIVEN** a complete OpenSpec document with an indented heading example, two populated scenarios and an empty named scenario
- **WHEN** the operator imports it with LF, CRLF or CR separators
- **THEN** the same two populated scenarios remain associated with their requirement at the same lines and the indented example remains in the first body

#### Scenario: IMP-016-08 Import nested OpenSpec sections

- **GIVEN** a Requirements section at level three containing two populated scenarios followed by a sibling notes section
- **WHEN** the operator imports the document
- **THEN** both scenarios belong to the imported requirement and the notes are excluded

### Requirement: IMP-017 Retire missing requirements and criteria

The importer SHALL preview retirements and atomically reconcile active requirements and criteria on apply, preserving identities and evidence for history and restoration.

#### Scenario: IMP-017-01 Reimport a smaller specification

- **WHEN** an import removes a requirement and a criterion of another requirement
- **THEN** current coverage excludes them, comparisons against the recorded base show removals and history remains accessible
- **AND** importing the original specification again restores the same identities.
