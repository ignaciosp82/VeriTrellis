## Decisions

Evaluate GenerateReport without executing checks. Use whole percentage thresholds and compare before rounding. Count confirmed automated regressions against an explicit base. Require comparable evidence for both revisions. A confirmed violation takes precedence over missing data. Exceptions apply only to a known violation, expire at a UTC instant and retain the original result. Reject invalid policies before evaluation.

## Risks

CI must trust the reviewed policy and system clock. A comparison can be unavailable on shallow checkouts. Preserve a distinct exit code for incomplete decisions.
