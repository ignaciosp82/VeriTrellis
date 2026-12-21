## Context

A symbol-level JSON scan may exit successfully with called vulnerabilities. An empty database can also look clean.

## Goals / Non-Goals

Preserve OSV severity semantics and keep offline fixtures independent of public advisory changes. No severity conversion or background network calls by vt.

## Decisions

Use the Go module path as selector and check it against the SBOM and roots. Require source/symbol, scanner version and database timestamp. Count distinct called symbols per advisory and module version. Retain uncalled advisories separately. Reject inconsistent evidence on import. Reuse bounded scanner capture, report rendering and worst-state aggregation with separate module and lockfile counts.

## Risks / Trade-offs

Public database failure blocks publication. Pages retains the last successful snapshot. Scans depend on platform, toolchain and database date. The scanner has no end marker, so require a successful process and complete JSON objects including config and SBOM.
