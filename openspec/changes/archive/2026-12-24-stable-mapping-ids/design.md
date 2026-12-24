# Design

## Context

Items without an ID are stored by source and heading. `local:<row-id>` addresses them on the command line.

## Goals / Non-Goals

Give mapping files a name that means the same in every clone. Command line arguments keep accepting `local:` numbers, which only refer to the database at hand.

## Decisions

- **Source and heading.** They already identify the stored item, and an import rejects duplicates, so the name is unique without new data.
- **Reject instead of warn.** A number that is right in one database can be wrong in CI, where nobody reads a warning. The error stops a result that cannot be trusted.
- **A short list of Git settings.** vt still ignores the user's Git configuration because it can run programs. It reads only `safe.directory`, `core.excludesFile`, `core.autocrlf` and `core.eol`. A repository cannot declare itself safe.
- **Recover on read.** SQLite needs write access to undo an interrupted transaction. vt opens the database for writing only when a journal exists, and the transaction still only reads.

## Risks / Trade-offs

Renaming a heading without an ID breaks its link, and the criterion becomes pending. An ID avoids that.
