## Implementation

- [x] Compare maintained scanners and select one with a deterministic offline advisory source.
- [x] Replace the synthetic scanner with a pinned OSV-Scanner run and validate its output before policy.
- [x] Add compliant, violation, missing-database and timeout cases, and test normalization on recorded output.
- [x] Install the scanner in CI, verify all four outcomes with vt, update the documentation and archive the change.
