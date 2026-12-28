## Context

The #152 contract separates single-run snapshots from authorization and synchronization. Old CLI consumers depend on stable evidence IDs and ordering.

## Decisions

Keep the existing evidence rows as a compatibility projection. Save normalized facts on the same connection in the same transaction. Each launch in a batch shares the invocation identity. Keep unfinished attempts partial. Do not retry commands on storage failure. Store only digests of sensitive configuration. Scope lookups by project and run using indexed keys and read-only transactions. Enforce size limits and validate detached snapshots. Test the common contract on disk.

## Risks

The additional schema needs a verified backup before upgrade. Roll back all DDL and data on failure. Reject incompatible schemas. Do not infer prior run boundaries. Revisit write amplification with #155 and parity with #157.
