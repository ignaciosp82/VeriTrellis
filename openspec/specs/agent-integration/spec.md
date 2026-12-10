# agent-integration Specification

## Purpose

Give coding agents a shared workflow for linking tests to imported scenarios and reporting verification evidence.

## Requirements

### Requirement: AGT-001 Integrate coding agents

VeriTrellis SHALL install a project-scoped skill for Claude Code, Codex and OpenCode that guides scenario-level test mapping and evidence collection.

#### Scenario: AGT-001-01 Install the shared workflow

- **GIVEN** a project directory
- **WHEN** an operator installs the integration for each supported agent
- **THEN** the skill is written to a supported discovery directory and repeat installation preserves local edits

#### Scenario: AGT-001-02 Follow a scenario mapping to verified evidence

- **GIVEN** an imported scenario with a criterion-level test selector and a matching verification profile
- **WHEN** the operator reads requirement details and previews verification in JSON, then executes the approved plan
- **THEN** the mapped selector is visible and the report contains current evidence for the scenario
