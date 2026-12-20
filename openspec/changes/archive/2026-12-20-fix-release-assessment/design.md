## Context
Release decisions use imported requirements. Status checks individual records but cannot see newly added requirements.

## Goals / Non-Goals
Keep release verification read-only and preserve the exit code contract. Leave gate policies and other commands unchanged.

## Decisions
Compare the import plan against the same SQLite snapshot used for the assessment. Stop when the scope is stale, before evaluating mappings against outdated criteria. Validate Git references even for stale scopes. For synchronized scopes collect each selector independently, preserve rejection precedence and copy manual provenance from the report.

## Risks / Trade-offs
An extra source comparison costs time but avoids mutating or trusting stale data. An incomplete scope cannot yield reliable coverage. Report refresh instructions instead of assessing a partial set.
