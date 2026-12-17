## Decisions

- Use OSV-Scanner 2.8.0. It reads npm, PyPI, Go, Maven and other lockfiles, uses the open OSV schema and supports an offline database, so a single published record is a complete fixture. Grype and Trivy need a generated database in their own formats; govulncheck covers Go only.
- Build the offline database for each run from committed OSV JSON records, with fixed archive timestamps, instead of committing a binary archive. Version 2.8.0 reads it from `<cache>/osv-scalibr/<ecosystem>/all.zip`; scan.py refuses other scanner versions.
- Treat exit code 0 as no findings and 1 as findings. Reject other exit codes, malformed JSON, an unscanned lockfile, findings without a GHSA severity label and an exit code that disagrees with the findings.
- Take severity from the GHSA label rather than deriving it from CVSS. A missing label is an incomplete result.
- Map the timed-out attempt to SEC-001-03, which already covers scanners that time out. The delay is simulated; the scan itself is real.
- Keep vt's core unchanged. A native scanner result format is future work.
