## ADDED Requirements

### Requirement: EXE-012 Attribute grouped Go results to each case

VeriTrellis SHALL read the event stream of a grouped Go run once and record the outcome of each approved case from its own events, giving no passing credit that the stream and the process exit do not support.

#### Scenario: EXE-012-01 Tell the cases of a failing package apart

- **GIVEN** a completed package run with a nonzero exit where some selected cases pass, others fail or are skipped, and some have subtests
- **WHEN** VeriTrellis reads the events
- **THEN** each case gets the outcome reported for its exact package and name, a passing case stays `PASSED` beside a failed one, and subtests, other packages and unselected cases decide nothing for it

#### Scenario: EXE-012-02 Give no credit to unsupported results

- **GIVEN** a compilation error, a package failure that no selected case explains, or a missing, unfinished, duplicate, contradictory, malformed or truncated result
- **WHEN** VeriTrellis settles the group
- **THEN** a missing or unfinished case is an `ERROR` of its own, an unexplained failure leaves no case `PASSED`, and an unreliable stream makes every case an `ERROR`

#### Scenario: EXE-012-03 Record a mixed group for every mapping

- **GIVEN** an approved batch whose package run mixes outcomes and supports several criteria with one case
- **WHEN** the run completes, exceeds its timeout or is interrupted
- **THEN** a completed run records separate evidence for every mapping in one transaction and keeps it in history and reports, a timeout records `TIMEOUT` for every mapping, and an interruption records nothing
