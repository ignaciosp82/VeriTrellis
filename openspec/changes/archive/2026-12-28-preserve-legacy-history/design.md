## Context

A legacy timestamp or process duration cannot determine which cases ran together. Imported records do not necessarily originate from the current workspace. The first UID of a group can name a process without having an observation.

## Decisions

Keep source rows in place and expose original fields through views. Relate only exact observed evidence. From schema 13 validate each stored snapshot on the migration connection and require an unambiguous local match. New local writes add links in the existing command transaction. Other records keep null links. Keep manual decisions separate. Never synthesize old fingerprints.

## Risks

Backfill work scales with stored normalized snapshots. Visit one at a time in key order. Refuse corruption and roll back DDL with all inserts. Do not retry external commands. Reads of previous versions remain read-only. Backup and restore remain necessary for downgrade after a successful upgrade.
