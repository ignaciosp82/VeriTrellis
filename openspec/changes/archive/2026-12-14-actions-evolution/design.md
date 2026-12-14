## Decisions

- In PR jobs, use the checked-out GitHub merge commit and its first parent as the endpoints. Keep both revisions in one workspace and verification store so evidence is comparable. Restore the candidate before writing reports, even when a baseline batch fails.
- Gate the job on the proposed revision's selected checks. A failing baseline is valid evidence for a recovery. Archive the reports and both available verification plans even when the candidate fails.
- Render the evolution JSON produced by `vt`, with a clear fallback for pushes, missing comparisons, and older releases. Link the artifact from the job summary.
- Run the pilot PRs on Linux. Use a digest-verified Linux package built from the merged report-evolution commit and mirrored only in the private pilot.
