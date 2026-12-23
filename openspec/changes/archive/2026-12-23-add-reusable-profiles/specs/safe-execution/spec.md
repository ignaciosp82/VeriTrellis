## ADDED Requirements

### Requirement: EXE-009 Share runner settings across explicit checks

VeriTrellis SHALL accept opt-in reusable Go, pytest and JUnit XML profiles with named selectors and optional per-check timeouts while preserving existing profiles and authorization rules.

#### Scenario: EXE-009-01 Expand named checks independently

- **GIVEN** multiple named selectors under a reusable runner with one timeout override
- **WHEN** configuration is loaded
- **THEN** each check has its own selector and effective arguments, inherits the execution policy and uses its own timeout or the shared default

#### Scenario: EXE-009-02 Reject invalid reusable declarations

- **GIVEN** invalid runner options, selectors, timeouts, duplicate names, unsupported overrides or incompatible isolation
- **WHEN** configuration is loaded
- **THEN** an actionable error identifies the declaration before any project command runs

#### Scenario: EXE-009-03 Preserve legacy plans and evidence identity

- **GIVEN** existing named and custom command profiles
- **WHEN** an equivalent reusable declaration replaces a supported profile with the same check name and effective settings
- **THEN** commands, defaults and evidence matching remain equivalent for the same revision and context and changed execution settings invalidate the match
