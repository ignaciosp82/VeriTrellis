# Design

## Context

A requirement is stored by source and key, and its external ID is unique in the project.

## Goals / Non-Goals

Follow requirements that have an ID. Without one, a title in another file is a different requirement, as before. Requiring evidence from profiles that never ran is out of scope.

## Decisions

- **The old file decides.** If the ID is still in its previous source, two files claim it and the import reports a conflict. Otherwise it moved.
- **Same row.** The import updates the source of the stored row, so criteria, evidence and recorded scope stay linked without copying anything.
- **Pending, not failed.** A timeout, an error or a skip says nothing about the behavior, so it withholds the verified state without reporting a failure.

## Risks / Trade-offs

Reusing the ID of a deleted requirement for another one in a different file keeps the old history. The same already happened within one file, and the preview shows the move.
