## Context

Each `osv-scanner` profile scans one lockfile, named by its selector. A
lockfile can be mapped to several criteria, and every criterion gets its own
evidence. Current evidence is what `vt status` selects for the revision. The
scan summary of FAILED evidence has at least one violation; ERROR and TIMEOUT
evidence keep only a reason.

## Decisions

- **Unit is the lockfile.** A check counts as a dependency scan when an
  `osv-scanner` profile handles its selector or it has current evidence with a
  scan. Each selector counts once, with its worst state over its criteria:
  violating, then incomplete, then compliant. Violations of a lockfile are the
  largest count among its current failing scans; the badge adds them up over
  lockfiles.
- **Green must be earned.** A lockfile is compliant only when its check is
  verified and a current complete scan passed. A configured profile without a
  current scan, or with only ERROR or TIMEOUT, is incomplete, so a skipped
  lockfile can't hide behind a passing one.
- **Red wins.** Any current violating scan makes the badge red, even if other
  lockfiles are incomplete, like a confirmed failure elsewhere.
- **Grey otherwise.** `unavailable` when the project has no scan checks or the
  revision is unknown (dirty tree, no Git), as for the other badges.
- **Always written.** The badge is part of every set, so its absence never
  reads as success; the message says unavailable instead.
- **Report field.** The counts live in the report summary
  (`dependency_scans`) so JSON consumers and the badge agree.
- **govulncheck stays out.** Its checks go through a pytest wrapper without a
  stored scan, so the badge can't tell them from other tests. A native format
  would add them later.

## Risks

Existing badge consumers that compare the whole set (like the gate pilot)
see one more file. The README and site of this repository don't show it,
because the project has no `osv-scanner` profile and the badge would always be
unavailable.
