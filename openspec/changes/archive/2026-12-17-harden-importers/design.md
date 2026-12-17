## Context

Spec Kitty missions now place requirement tables under `### Functional Requirements`, `### Non-Functional Requirements` and `### Constraints` within `## Requirements`. Stories use the Spec Kit `### User Story N - Title` layout under a `# Mission Specification:` title.

## Goals / Non-Goals

Recognize the documented layouts without changing existing references. Inferring links between stories and functional requirements remains out of scope.

## Decisions

Remove the byte order mark in the shared Markdown reader so every importer sees the same first line. Accept Spec Kitty section names at heading levels 1 to 3, ignoring section numbers and template hints such as `*(mandatory)*`. Read stories with the Spec Kit grammar as `#story-N`. Keep success outcomes under a single `#success-criteria` requirement across subsections, in Spec Kit and Spec Kitty. In SpecTorque acceptance sections, treat deeper headings as grouping and accept only listed or identified entries below them. Table rows never start a criterion.

## Risks / Trade-offs

Projects that imported SpecTorque subsection text as criteria will see those criteria retired on the next import.
