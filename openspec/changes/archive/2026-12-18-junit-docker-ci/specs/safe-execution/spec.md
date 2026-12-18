## MODIFIED Requirements

### Requirement: EXE-008 Verify the exact JUnit XML test case

VeriTrellis SHALL use JUnit XML reports written during an approved execution to normalize the outcome of the exact test case selected by the profile.

#### Scenario: EXE-008-04 Return reports from an isolated container

- **GIVEN** a `junit-xml` profile in Docker mode whose command prints output and writes a report to `{report_dir}`
- **WHEN** the command runs in the constrained container and exits
- **THEN** `{report_dir}` resolves to a report directory outside the container worktree, only that directory reaches standard output, as an archive, the command's exit status is preserved and no report reaches the host worktree
