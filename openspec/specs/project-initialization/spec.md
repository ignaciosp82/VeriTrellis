# Project Initialization

## Purpose

Prepare local configuration and storage for a project (CA-001).

## Requirements

### Requirement: INIT-001 Initialize project state

`vt init` SHALL create project configuration and SQLite state in the current project directory and report its discoveries.

#### Scenario: INIT-001-01 Initialize a Git project

- **GIVEN** a Git project with a Markdown specification and a test framework marker
- **WHEN** the user runs `vt init` from its root
- **THEN** the CLI reports the detected Git repository, specification, and test framework, creates configuration and storage, and leaves the application files unchanged

#### Scenario: INIT-001-02 Reinitialize an existing project

- **GIVEN** a project with existing VeriTrellis configuration and state
- **WHEN** the user runs `vt init` again
- **THEN** the configuration and stored project identity are preserved

#### Scenario: INIT-001-03 Initialize in everyday directories

- **GIVEN** a project with a directory that the user cannot read, a path with `?`, `%` or `#`, or a configuration that starts with a byte order mark
- **WHEN** the user runs `vt init` and then `vt status`
- **THEN** both commands use the database inside the project
