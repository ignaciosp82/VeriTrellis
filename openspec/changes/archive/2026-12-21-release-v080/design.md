## Decisions

The first candidate from #102 was blocked by incomplete comparisons. After #103, promote the approved v0.8.0-rc.2 commit 6d0e33e to v0.8.0. Keep updated template pins and receipts in a follow-up commit because they depend on the published stable assets. Run the official candidate against the two tagged checkouts using a shared database, the committed verification profiles and the default release policy. Require APPROVED before promotion.

Check archive digests and binaries on the six native targets. Check the actual gate decisions, revision IDs and evidence links from the JavaScript pilot. Retain the expected negative job as failure evidence.

## Risks

A red pilot job can indicate a setup error. Only a failed discount check paired with a recorded regression counts. A missing result or an incomplete release assessment blocks promotion.
