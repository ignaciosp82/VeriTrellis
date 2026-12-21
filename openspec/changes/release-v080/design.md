## Decisions

Use the main merge of #102 for both tags. Run the official candidate against the two tagged checkouts using a shared database, the committed verification profiles and the default release policy. Require APPROVED before promotion.

Check archive digests and binaries on the six native targets. Check the actual gate decisions, revision IDs and evidence links from the JavaScript pilot. Retain the expected negative job as failure evidence.

## Risks

A red pilot job can indicate a setup error. Only a failed discount check paired with a recorded regression counts. A missing result or an incomplete release assessment blocks promotion.
