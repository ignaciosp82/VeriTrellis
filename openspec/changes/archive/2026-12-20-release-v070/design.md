## Decisions

- Tag `v0.7.0-rc.1` and `v0.7.0` on the same commit (951193c, the merge of PR #88), already checked by project CI. The database schema moves from 8 to 9 (the scan summary on evidence) and migrates automatically; a database written by v0.6.0 was upgraded by the candidate's source and kept its evidence.
- A review of main before the candidate found no functional bugs. It added the ignored base dependency graph warnings to the HTML report, singular forms in the dashboard scan line and a moved doc comment (PR #88).
- The receipts refresh is folded into PR #83 instead of a separate closing pull request, because the receipts must be captured from jobs that ran the new gate template and PR #83 cannot pass its receipt checks without them.
- The pilot branches only change `VT_VERSION`, with new commits and merges and no history rewrite. Every receipt job is repeated with the new templates.
