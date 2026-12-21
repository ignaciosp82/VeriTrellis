## Decisions

Fix the two review findings before the first candidate (PR #120). Promote the commit of v0.9.0-rc.1, 98702284, to v0.9.0 once the pilot and the assessment pass. Keep updated template pins and receipts in a follow-up commit because they depend on the published stable assets.

Run the official candidate against the v0.8.0 and v0.9.0-rc.1 checkouts with a shared database, the committed verification profiles and the default release policy. Require APPROVED before promotion.

## Risks

Six v0.8.0 checks for REL-002 and REL-003 fail at the base with the new binary, because those tests expect `vt gate` to stay indeterminate for verified additions. #110 changed that on purpose. They pass at the target, so they are recoveries and cannot hide a regression.

A red pilot job can indicate a setup error. Only a failed discount check paired with a recorded regression counts.
