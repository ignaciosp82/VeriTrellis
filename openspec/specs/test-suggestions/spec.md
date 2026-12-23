# test-suggestions Specification

## Purpose

Help reviewers find existing tests for uncovered criteria while they keep every decision and all project data stays local.

## Requirements

### Requirement: SUG-001 Suggest tests for uncovered criteria

The CLI SHALL rank existing local tests for criteria without tests with a deterministic local provider, explain each candidate, and link one only when a person approves the reviewed change of the mapping file. It SHALL record each decision and SHALL NOT send project data to a remote service or treat a decision as evidence.

#### Scenario: SUG-001-01 Rank local tests with a rationale

- **GIVEN** criteria without tests and a worktree with profiles, Go tests or pytest functions
- **WHEN** a person runs `vt suggest` twice
- **THEN** both runs list the same candidates, best first, with a score and the words or criterion ID they share, and criteria without a match say so

#### Scenario: SUG-001-02 Dismiss a suggestion

- **GIVEN** a listed suggestion
- **WHEN** a person dismisses it
- **THEN** no mapping changes, the decision is recorded and the test is not suggested again for the same criterion text, even when agents left the maximum number of requests waiting

#### Scenario: SUG-001-03 Accept a suggestion

- **GIVEN** the reviewed diff of a suggestion
- **WHEN** a person approves its digest
- **THEN** the mapping file holds the new link, the decision is recorded and only a separate successful run supplies passing evidence

#### Scenario: SUG-001-04 Refuse other selectors and providers

- **GIVEN** a selector that is unknown or not suggested, a digest of another state, or a configured provider other than `local`
- **WHEN** a person asks for a decision or a listing
- **THEN** the command fails, changes no mapping and records nothing

#### Scenario: SUG-001-05 Name Python tests as pytest does

- **GIVEN** Python files with multi-line strings, nested functions, nested classes, `unittest.TestCase` classes and conditional definitions
- **WHEN** vt lists the local tests
- **THEN** it names the tests that pytest collects by default and none that only appear in a string or inside a function

#### Scenario: SUG-001-06 Recognize tests covered by a reusable scope

- **GIVEN** a reusable profile whose `match_prefix` covers an unmapped test
- **WHEN** a person lists suggestions or reviews a mapping proposal for that test
- **THEN** vt names the profile that will run it and asks for a new profile only for tests outside every scope
