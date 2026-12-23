## ADDED Requirements

### Requirement: PRF-002 Migrate repeated profiles without changing their checks

The CLI SHALL propose moving standalone profiles that repeat runner settings into reusable groups, keep the name, selector, timeout, image and process isolation of every check, and rewrite the configuration only when a person approves the reviewed change. It SHALL keep profiles that a group cannot express and explain why.

#### Scenario: PRF-002-01 Preview the migration

- **GIVEN** repeated profiles next to profiles with custom arguments, other formats or other settings
- **WHEN** a person runs `vt profiles migrate`
- **THEN** the preview shows the configuration diff, states that mappings do not change, lists each kept profile with a reason and the effect on earlier evidence, and changes no file

#### Scenario: PRF-002-02 Apply an equivalent configuration once

- **GIVEN** a reviewed migration
- **WHEN** a person approves its digest, compares the verification previews and repeats the command
- **THEN** every check resolves to the same plan apart from the reviewed package arguments, custom commands, timeouts and comments remain, a changed configuration or option invalidates the approval, and the repetition changes nothing

#### Scenario: PRF-002-03 Roll back a failed migration

- **GIVEN** a migration whose written file does not pass its check
- **WHEN** the command ends
- **THEN** the previous configuration is back in place, a later change by someone else is not overwritten, and the error says which happened

#### Scenario: PRF-002-04 Keep evidence and reject old approvals

- **GIVEN** evidence and an approval from before the migration
- **WHEN** the migrated commit is verified and compared with its parent
- **THEN** history keeps the earlier results, unchanged plans use the base evidence, checks with changed arguments show no base evidence, and the old approval is rejected
