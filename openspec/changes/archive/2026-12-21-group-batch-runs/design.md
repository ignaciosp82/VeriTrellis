## Context

`SharedRuns` (EXE-007-03) already ran each distinct command once per batch, but `executeVerification` still called `PrepareVerification` for every plan. That function loads the configuration, resolves the profile, runs `cleanRevision` (`rev-parse --show-toplevel`, `config --get-regexp`, `ls-files`, `status`, `rev-parse HEAD`), reads the requirement and the evidence history of all its criteria, loads the mappings and parses every specification source. After the run or the reuse, the same transaction ran `cleanRevision` again, loaded the configuration and checked the migration. With N checks that is O(N) work repeated N times, plus history reads that grow with every batch.

## Decisions

- **Validate per shared run, not per check.** The safety property is that a command only runs, and an outcome is only recorded, for plans that still match the current project. Grouping keeps it: the whole group is prepared again from one snapshot right before its command starts, and recorded right after it in the same write transaction, after one revision check. There is no longer a window between the run and the record of later plans, so a change can no longer slip in between them.
- **Same plan as a single check.** `verificationSnapshot.plan` mirrors `PrepareVerification` (profile, requirement, criterion, source match, `buildVerificationPlan`), so approvals are identical. `TestBatchRunGroups` compares the context a single `vt verify` records with the shared record of the same plan.
- **All or nothing per group.** If any plan of a group changed, the group is blocked before its command starts. Previously earlier plans of the group could already be recorded when a later one failed; the batch stopped in both cases.
- **Single checks unchanged.** A group of one plan, including `vt verify` and MCP verification, still uses `PrepareVerification`, so a small check in a large project does not load the whole snapshot.
- **No history in planning.** `readActiveRequirements` reads requirements and criteria without evidence. `PrepareAllVerification` used the status reader, which also read the whole evidence history.

## Measurements

Synthetic OpenSpec project, 1 requirement per 5 criteria, criteria alternately mapped to 2 local profiles (`/bin/true`, `sh -c 'exit 0'`), Linux container with 4 vCPU. Git runs through a wrapper here, so process launches cost more than on a plain machine; the counts are what matters.

| Checks | Before | After |
| --- | --- | --- |
| 500 | 113 s, 2,004 Git status inspections, 48,099 processes | 0.75 s, 6 inspections |
| 5,000 | about 33 minutes (issue #117) | 1.5 s |

A second batch on the same database, after 5,000 more evidence records, took the same 1.5 s.
