## Why

The JavaScript pilot validates the Linux package. Verify the published Windows and macOS packages in the same downstream project before publishing the stable release.

## What Changes

- Run the passing scenario on Linux, Windows, and macOS and preserve the intentional Linux failure.
- Pin the reusable workflow to the stable version once its release is published.

## Capabilities

### Modified Capabilities

- `binary-distribution`
