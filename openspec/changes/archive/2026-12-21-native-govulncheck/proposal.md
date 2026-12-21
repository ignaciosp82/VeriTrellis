## Why

The offline Go policy exercises one advisory. It cannot supply current dependency evidence for the published security badge.

## What Changes

- Read govulncheck source scans directly and retain reachability and database metadata.
- Scan the repository against the public Go database alongside deterministic fixtures. Update the Go patch level to address called standard library findings.
- Include both native scanners in reports and badges and expose the security badge on the README and site.

## Capabilities

### Modified Capabilities

- dependency-security
- verification-badges

## Impact

Optional scan fields in reports and signed bundles, local and Docker execution, self-verification, documentation and Pages. Live verification requires network access.
