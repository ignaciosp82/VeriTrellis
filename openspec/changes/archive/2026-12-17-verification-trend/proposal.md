## Why

`vt history <id>` lists the attempts of one requirement and `vt diff` compares two revisions. Nobody can see how verification evolved over several commits: when a requirement regressed, when it recovered, which commits have no evidence and when the scope changed (ROADMAP 13.6).

## What Changes

Add `vt history --trend [--limit n] [--format text|json]`. It walks the first-parent ancestry of HEAD, oldest first, and reports for each revision the requirements in scope, how many were verified, failed, partially verified or had no evidence, regressions and recoveries against the previous revision, requirements and criteria added or removed, and the evidence IDs behind each state. Revisions without evidence appear as gaps. The command only reads Git and the database.

## Capabilities

### Modified Capabilities

- evidence: summarize recorded verification across revisions.

## Impact

CLI (`vt history`), documentation, README, ROADMAP 13.6, site and self-verification mappings. No schema change.
