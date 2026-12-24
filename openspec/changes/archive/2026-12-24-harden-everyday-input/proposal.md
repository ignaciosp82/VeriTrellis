# Proposal

## Why

A review before v0.11.0 ran vt with interrupted commands, hostile text and uncommon file names. It found cases where vt left processes running, hid text from the person approving or ignored valid input.

## What Changes

- A stopped local check ends with every process it started. `go test` used to leave its test binary running.
- Control characters in requirement text are visible in the terminal. A title could erase the lines of an import preview.
- A line that starts with inline code between triple backticks no longer hides the requirements after it.
- Mappings, `match_prefix` and dependency graphs accept names with brackets, such as `app/[id]/page.tsx`.
- vt names `vt init` when the clone has no database, and reports an interruption as such.

## Capabilities

### New Capabilities

### Modified Capabilities

- `safe-execution` covers child processes and the text shown for approval.
- `requirements-import` tells inline code from a code block.
- `revision-comparison` and `traceability` accept brackets in file names.

## Impact

Approvals, evidence and the database schema stay the same. A document with such inline code can import requirements that were missing before.
