## Context
Current archives contain a single executable. Dependencies vary by platform.

## Goals / Non-Goals
Keep executable paths stable. Existing published archives stay unchanged.

## Decisions
Use the release target and build settings to enumerate Go modules. Include their license, notice and patent files with Go's notices. Compare packaged documents with expected contents before running the executable.

## Risks / Trade-offs
Unusual or nested license layouts need manual review. Fail packaging on missing module licenses. Support comparison with revisions predating LICENSE.
