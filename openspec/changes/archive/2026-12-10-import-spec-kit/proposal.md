## Why

Spec Kit specifications reuse IDs such as FR-001 across features and define
acceptance scenarios under user stories. Importing them needs a dedicated adapter.

## What Changes

- Recognize configured Spec Kit feature specifications.
- Preserve functional requirements, story acceptance scenarios and success criteria.
- Scope requirement references to their source file.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `requirements-import`: import the documented Spec Kit feature layout.

## Impact

Markdown discovery, requirement references, examples and tests.
