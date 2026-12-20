## Why
Issue #93 reproduced approval with an unimported requirement, missing diagnostics for mixed outcomes and lost manual review provenance.

## What Changes
Require a synchronized candidate scope for approval. Report missing checks alongside failures and keep the origin of imported manual reviews.

## Capabilities
### Modified Capabilities
- release-verification: strengthen the read-only assessment.

## Impact
Release decisions, diagnostics, CLI documentation and regression coverage. No database or bundle schema changes.
