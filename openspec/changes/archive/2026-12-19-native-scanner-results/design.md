## Context

OSV-Scanner 2.8.0 exits 0 without findings, 1 with findings, 127 on errors
(missing offline database, unreadable lockfile) and 128 when no package
source is found. With `--format json --all-packages -L <lockfile>` it writes
one result per scanned source, listing every package and, for affected ones,
the full OSV records. GitHub-reviewed advisories carry a qualitative label in
`database_specific.severity`. The pilot's `scan.py` already encoded these rules.

## Decisions

- **Format, not a scanner integration.** `result_format = "osv-scanner"` only
  changes how vt reads the run. The project still writes the full command, so
  online or offline mode, the database location and the scanner version stay
  visible in the approved plan. vt never downloads advisories.
- **Selector is the lockfile.** The selector names the lockfile relative to the
  project root with forward slashes, and the report must contain exactly one
  `lockfile` source whose path ends with it. A report for another file, or for
  several, is `ERROR`. Each lockfile gets its own profile and mapping.
- **Coherence before policy.** `ERROR` with a reason when the exit code is not
  0 or 1, stdout is not a JSON report or exceeds 32 MiB, no package is listed
  (the command must use `--all-packages`), a package has no name or version, a
  finding has no advisory ID or GitHub severity label, or the exit code
  disagrees with the findings. For exit codes other than 0 and 1 the last line
  of the scanner's standard error is appended to the reason.
- **GitHub labels only.** Severity comes from `database_specific.severity`,
  as in the pilot. Records without the label (some Go, PyPI or OSS-Fuzz
  advisories) give `ERROR` instead of a guessed level from a CVSS vector, so a
  scan never passes on an unrated finding.
- **Threshold.** `security.minimum_severity` applies to every `osv-scanner`
  profile of the project. The default `low` fails on any finding, matching the
  scanner's own exit code; raising it is an explicit, reviewed choice. The
  value is part of the plan, so the approval digest, the shared-run key and the
  portable execution context change with it. Plans of other formats omit it
  and keep their digests.
- **Stored scan.** `scan_json TEXT NOT NULL DEFAULT ''` on
  `verification_evidence`, empty for other formats. It keeps every finding,
  including those below the threshold, plus the number of violations. `ERROR`
  and `TIMEOUT` keep only the reason. Evidence type defaults to `analysis`.
- **Bundles.** `scan` is an optional field of automated records in
  `veritrellis.evidence/v1`, omitted for other evidence, so existing bundles
  are unchanged. Import checks it against the result (for example `PASSED`
  without violations) and treats a different scan for the same evidence ID as
  a conflict. Older vt releases reject bundles that contain it.
- **Pilot.** Profiles call OSV-Scanner with `--local-db-path`, the flag behind
  `OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY`, because vt does not pass arbitrary
  environment variables to profiles. The harness builds the database in an
  ignored directory; the timeout case still delays the scan with a small
  wrapper.

## Risks

- `--local-db-path` is hidden in 2.8.0. The pilot pins the version and the
  update steps say to check it.
- A real project with unrated advisories gets `ERROR` until it accepts or
  removes them; the guide explains how to read the reason.
