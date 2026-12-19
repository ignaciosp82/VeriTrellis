## Decisions

- Tag `v0.5.1-rc.1` and `v0.5.1` on the same commit (dc39633, the merge of PR #75), already checked by project CI. It contains the fix from PR #74 and no database or configuration change, so v0.5.1 is a drop-in replacement for v0.5.0.
- A review of main before the candidate found no blocking bugs.
- The candidate release workflow needed a second attempt because the Windows arm64 job could not download Python (connection refused); only that job was re-run, so all binaries come from the tagged commit.
- The pilot branches only change `VT_VERSION`, with new commits and merges and no history rewrite. Every receipt job is repeated with the new templates.
