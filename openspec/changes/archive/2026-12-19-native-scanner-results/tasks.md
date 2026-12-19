## 1. Runner

- [x] 1.1 Add the `osv-scanner` result format with selector validation and `security.minimum_severity`.
- [x] 1.2 Capture the report and the end of standard error locally and in Docker, and normalize them into a scan summary.
- [x] 1.3 Add schema version 9 with `scan_json`; read older databases without it.

## 2. Show and carry

- [x] 2.1 Show the scan in `vt verify`, JSON, Markdown and HTML reports and the dashboard.
- [x] 2.2 Carry the scan in evidence bundles and validate it on import.

## 3. Verify

- [x] 3.1 Test outcomes, thresholds and incoherent reports on recorded OSV-Scanner output.
- [x] 3.2 Test the CLI end to end with a stand-in scanner, including export and import.
- [x] 3.3 Move the pilot to the native format and check its four outcomes with the real scanner in CI.
- [x] 3.4 Map SEC-001 and SEC-003 in self-verification.

## 4. Document

- [x] 4.1 Document the format, the setting, the guide for real projects, data model, DESIGN 13.2, README and site.
- [x] 4.2 Merge the delta into `openspec/specs/dependency-security` and archive the change.
