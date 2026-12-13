## Decisions

- Test one native architecture per OS in the JavaScript pilot. The release workflow continues to smoke-test all six packages.
- Use Python's standard library for portable SHA-256 verification and extraction. Keep the existing approved `vt verify` batch and report checks.
- Mirror the original packages and checksum manifest in the private pilot, using its repository token in Actions.
- Require passing candidate runs on all three platforms and a Linux failure with recorded evidence before publishing the stable tag. Verify the stable assets again through the pilot.
