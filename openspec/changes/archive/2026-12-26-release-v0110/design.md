## Decision

Use commit 192a468 for both rc.2 and stable after the importer corrections in #219. Assess each tag independently. When comparing with v0.10.0, align the verification directory and Go profiles while preserving each revision’s sources, requirements and test mappings.

## Risks and rollback

A passing build alone cannot demonstrate that a downstream regression blocks a change. Check the failing and recovered revisions separately. Keep the prior packages available so consumers can restore their previous template pins.
