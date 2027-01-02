## MODIFIED Requirements

### Requirement: IMP-004 Operate without source tools

The scanner and importer SHALL work on local artifacts without running or installing the tools that produced them.

#### Scenario: IMP-004-01 Import offline

- **GIVEN** a supported local artifact and an environment with neither network access nor the source tool installed
- **WHEN** the user scans and imports the artifact
- **THEN** both operations complete using local files
- **AND** the offline acceptance replay works as an unprivileged container user even when the host uses umask 077 and an owner-only executable
