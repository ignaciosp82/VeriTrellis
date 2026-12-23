## ADDED Requirements

### Requirement: EXE-014 Resolve shared execution contexts once

VeriTrellis SHALL read an executable and query a Docker image once for all the profiles of a plan that share them, and SHALL resolve them again before each launch.

#### Scenario: EXE-014-01 Prepare many profiles with one tool

- **GIVEN** profiles that share an executable or a Docker image
- **WHEN** VeriTrellis prepares a plan, a comparison or a status
- **THEN** it reads the executable and queries the image once, each profile keeps its own arguments and settings, and the next plan notices a changed executable

#### Scenario: EXE-014-02 Block a tool that changed after approval

- **GIVEN** an approved batch
- **WHEN** its executable changes before the run
- **THEN** the run is blocked and records nothing
