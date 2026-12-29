## Decisions

Use a distinct SQLite application identifier and version 17 only in the experimental build. Only empty databases can be initialized. Keep all existing constraints and links. Allocate automated IDs inside the existing immediate transaction, after filtering import duplicates. Fail on integer exhaustion before a batch is published. Preserve recorded-time ordering explicitly.

## Validation

Compare native group writes, storage and full snapshot reads. Test signed import and replay, chronology, writer contention, mode separation, aborts and exhaustion. Require existing CI for normal builds.
