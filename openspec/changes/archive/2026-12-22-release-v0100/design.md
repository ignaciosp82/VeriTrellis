## Decisions

Fix the findings of both reviews before the first published candidate (PRs #129 and #131). Promote the commit of v0.10.0-rc.2, 4efef33, to v0.10.0 once the pilot and the assessment pass. Keep updated template pins and receipts in a follow-up commit because they depend on the published stable assets.

Build the macOS arm64 package on `macos-26` (PR #132). v0.10.0-rc.1 was tagged on 24328e2 but never published, because GitHub gave no `macos-15` arm64 runner in six attempts. The tag stays, and the next candidate is rc.2 instead of a moved tag. The downstream template uses `macos-26` for the same reason.

Change the action versions of the downstream template together with the v0.10.0 pin. Both invalidate the template fingerprint, so the pilot jobs run again once.

Run the official candidate against the v0.9.0 and v0.10.0-rc.2 checkouts with a shared database, the committed verification profiles and the default release policy. Require APPROVED before promotion.

## Risks

macOS arm64 runners can still be short of capacity. A release job cancelled for that reason is run again without changing the tag.

A red pilot job can indicate a setup error. Only a failed discount check paired with a recorded regression counts.
