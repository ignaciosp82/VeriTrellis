## Why

After #199 and #219, parser checks alone cannot prove that the CLI preserves every accepted criterion or rejects an ambiguous reimport (#203).

## What Changes

Exercise OpenSpec and Spec Kit imports from Markdown through stored status. Check that ambiguous headings reach conflict detection and that rejected imports leave the prior requirements intact.

## Capabilities

Existing requirements-import scenarios IMP-003 and IMP-016 cover these behaviors. This test-only change introduces no specification delta.

## Impact

Go tests only. The decision on story-only Spec Kit documents stays with #100.
