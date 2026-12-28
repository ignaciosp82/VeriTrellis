## Context

A committed partial invocation is visible before a later verification group runs. It is independent of remote synchronization, which SQLite does not track.

## Decisions

Read one snapshot of normalized history using the configured project ID or the persistent local ID. Status inspects run headers. Stats also counts each definition once on disk and once per reference logically, checks record and length accounting and uses fact block headers to measure compression. Count metadata in both totals. Report SQLite page bytes separately, across all projects. Do not equate the filesystem or compatibility tables with project payloads.

## Risks

Diagnostics scan local history and can delay writers. Read one header at a time and inspect only fact prefixes, avoiding payload decompression. SQLite can use temporary space proportional to the number of unique definition keys to detect orphaned definitions. These counts do not validate payload integrity. Reject missing databases, unsupported schemas and invalid accounting without printing partial totals. Keep `--` as a literal requirement escape.
