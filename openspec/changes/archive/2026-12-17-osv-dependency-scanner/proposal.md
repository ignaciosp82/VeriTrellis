## Why

The dependency scan pilot used a synthetic exact-match scanner and invented advisories. Roadmap section 13.2 asks for a maintained scanner with a versioned advisory source and a TIMEOUT outcome in CI.

## What Changes

- Run a pinned OSV-Scanner offline against committed npm lockfiles and a published OSV advisory fixture.
- Validate the scanner's exit code and JSON before applying the severity threshold.
- Exercise a real scanner failure for ERROR and an expired attempt for TIMEOUT.

## Capabilities

### Modified Capabilities

- dependency-security: maintained scanner, versioned advisories and timed-out scans.

## Impact

The dependency scan example, CI self-verification job, self-verification pilot summary, README and roadmap.
