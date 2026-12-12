## Why

Users need installable VeriTrellis binaries and independently verifiable download checksums.

## What Changes

- Build portable archives for Windows, macOS, and Linux on amd64 and arm64.
- Include version and commit information in each executable.
- Verify archive bytes and packaged CLI behavior before publishing assets to GitHub Releases.

## Capabilities

### New Capabilities

- `binary-distribution`: package and verify tagged releases.

## Impact

CLI version output, release tooling, GitHub Actions, and installation documentation.
