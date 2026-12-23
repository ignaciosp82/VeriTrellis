# agent-integration Specification

## Purpose

Give coding agents a shared, up-to-date workflow for linking tests to imported scenarios, running approved verification, analyzing change impact and reporting verification evidence.

## Requirements

### Requirement: AGT-001 Integrate coding agents

VeriTrellis SHALL install a project-scoped skill in the skill directory of each selected coding agent, defaulting to the shared Agent Skills location, that guides agents through scenario-level test mapping, approved verification, change impact, failure investigation and release tasks, and SHALL keep installed copies up to date without overwriting local edits.

#### Scenario: AGT-001-01 Install the shared workflow

- **GIVEN** a project directory
- **WHEN** an operator installs the integration without an agent and for each supported agent, including several agents that share a directory
- **THEN** the skill and its reference files are written to `.agents/skills` by default and to each agent's discovery directory, each shared directory is written once, and an unknown agent is rejected

#### Scenario: AGT-001-02 Follow a scenario mapping to verified evidence

- **GIVEN** an imported scenario with a criterion-level test selector and a matching verification profile
- **WHEN** the operator reads requirement details and previews verification in JSON, then executes the approved plan
- **THEN** the mapped selector is visible and the report contains current evidence for the scenario

#### Scenario: AGT-001-03 Update installed copies and preserve local edits

- **GIVEN** a copy installed by v0.4.0 without a manifest, a copy whose files match its manifest but not the bundled skill, a copy with Windows line endings and a copy with local edits
- **WHEN** the operator installs the integration again, with and without `--force`
- **THEN** the older copies are updated, line endings alone are not edits, nothing is written while a selected copy has local edits unless `--force` replaces them, and unedited files dropped from the bundle are removed

#### Scenario: AGT-001-04 Check whether the skill is current

- **GIVEN** missing, current, outdated and edited copies
- **WHEN** the operator runs `vt integrate --check`
- **THEN** each copy reports its state, nothing is written, and the command fails unless every selected copy is current

#### Scenario: AGT-001-05 Keep the skill in step with the CLI

- **GIVEN** the bundled skill and the commands listed by `vt --help`
- **WHEN** the CLI documentation check runs
- **THEN** it fails if the skill omits a command or shows a `vt` command or flag that does not exist

### Requirement: AGT-002 Guide agents through resolved requests

The installed skill SHALL describe every MCP tool and input that the server offers, and SHALL guide agents to preview a selection, settle ambiguity and read each result.

#### Scenario: AGT-002-01 Follow the request workflow from each agent

- **GIVEN** the skill installed for Codex, Claude Code and OpenCode in a fixture project
- **WHEN** a client with the name of each agent previews, requests and reads a grouped verification that a person approves
- **THEN** the guide in that agent's skill directory names every offered tool and input, the request matches its preview, and the agent reads one passing result with evidence for each check
