# profile-management Specification

## Purpose

Help people set up and maintain verification profiles while they review every configuration change.

## Requirements

### Requirement: PRF-001 Discover reusable profiles from project files

The CLI SHALL propose reusable profiles for declared tests that no profile covers, explain each candidate from project files, and add them to the configuration only when a person approves the reviewed change. It SHALL NOT run project code or test tools, install dependencies or change existing settings.

#### Scenario: PRF-001-01 Explain candidates in a mixed project

- **GIVEN** a repository with Go, Python and JavaScript tests and a Go module outside the root module
- **WHEN** a person runs `vt profiles discover`
- **THEN** each Go and Python candidate names its scope, runner, test count and the files that identify it, tests without a supported runner are listed with a reason, and the applied groups run newly mapped tests of both languages

#### Scenario: PRF-001-02 Flag ambiguous candidates

- **GIVEN** Python tests without a reference to pytest, several Python projects, or a mapped test that the group cannot run
- **WHEN** a person previews the proposal
- **THEN** the candidate states the ambiguity and stays out of the change until the person selects it by name

#### Scenario: PRF-001-03 Preview without side effects

- **GIVEN** a project whose test files and tools would leave a trace if they ran
- **WHEN** a person previews the proposal
- **THEN** no project code or tool runs and no file changes

#### Scenario: PRF-001-04 Apply the reviewed change once

- **GIVEN** a reviewed proposal and a configuration with its own profiles, comments and scopes
- **WHEN** a person approves its digest and then repeats the command
- **THEN** the groups are appended without changing existing content or overlapping existing scopes, a changed configuration invalidates the approval, and the repetition changes nothing
