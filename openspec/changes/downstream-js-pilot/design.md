## Decisions

- Use v0.2.0-rc.1 and verify the downloaded Linux archive against its SHA-256 manifest.
- Use node:test with the generic exit-code profile in the pilot. Preserve the same scenario and test in both branches.
- For private pilot CI, mirror the two unmodified assets into the private pilot repository. Its repository token only reads that mirror.
