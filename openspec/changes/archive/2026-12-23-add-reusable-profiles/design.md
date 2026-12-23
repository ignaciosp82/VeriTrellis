# Design

## Context

Verification, comparison, MCP and evidence matching look up a named profile with one selector.

## Goals / Non-Goals

Share configuration while keeping named checks explicit. Defer implicit selection (#136), grouped launches (#137–139), discovery and migration.

## Decisions

Expand each entry in `reusable_profiles.<group>.checks` to an ordinary named profile at load time. Preserve that name across rewrites. A check supplies a selector and optional timeout only. Inherit the group command, format and image and apply global security policy. Reject unsupported fields in the opt-in table. Go takes one executable and derives a literal test filter and import path from a validated selector. Pytest uses the existing bridge. JUnit XML retains a fixed report-producing command.

## Risks / Trade-offs

Explicit bindings still repeat selectors from mappings until automatic matching lands. Unique names prevent overwrites. Validate without probing executables or Docker. Legacy declarations keep their current defaults and validation timing.
