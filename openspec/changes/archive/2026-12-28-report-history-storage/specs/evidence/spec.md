## ADDED Requirements

### Requirement: EVD-022 Report local history storage and synchronization limits

The CLI SHALL report a read-only project snapshot through `vt history status` and `vt history stats` in text and JSON, separating completion, synchronization, deduplication, compression and whole-database size.

#### Scenario: EVD-022-01 Inspect empty local storage

- **WHEN** both commands inspect a new local database
- **THEN** counts are zero and pending synchronization is unknown in text and null in JSON

#### Scenario: EVD-022-02 Measure repeated history

- **WHEN** multiple runs reference the same definitions
- **THEN** stats counts each attempt and reports separate bytes saved by reuse and compression along with logical, stored and whole-database bytes

#### Scenario: EVD-022-03 Distinguish partial runs from synchronization

- **WHEN** local runs include an incomplete invocation and remote synchronization is unavailable
- **THEN** both formats report partial runs separately and keep the number of pending records unknown

#### Scenario: EVD-022-04 Refuse unavailable or inconsistent storage

- **WHEN** stats encounters an unsupported schema or inconsistent size accounting
- **THEN** it fails without changing storage or printing misleading totals
