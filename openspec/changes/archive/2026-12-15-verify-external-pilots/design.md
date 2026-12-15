## Context

Release scenarios concern published binaries. A local build cannot serve as an official release.

## Goals / Non-Goals

Exercise real CI jobs and check their recorded outcomes. Keep released versions distinct from the working tree.

## Decisions

Retain sanitized receipts with provider IDs, version, digest checks, outcomes and evidence references. Bind replay to relevant source fingerprints. Run the parent's approved profiles in the same disposable database before importing the current snapshot.

## Risks / Trade-offs

Receipt validation is offline and cannot establish continuing provider availability. Comparing two revisions increases CI time. First commits have no parent.
