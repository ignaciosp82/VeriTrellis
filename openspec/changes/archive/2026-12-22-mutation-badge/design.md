## Decisions

- **Same rules as the security badge.** One state per target, worst state first, grey for anything not proven by a current complete report.
- **One score.** Killed and survived mutants are added over the judged targets, so large files weigh more than small ones. An average of percentages would hide that. The color comes from each target's own result, so a target below its minimum is red even when the total is above it.
- **No score while incomplete.** A green or grey percentage that leaves out a target would overstate what was checked.
- **Rounded down** to one decimal, so a survivor never shows as 100%.

## Risks

- Targets that overlap, such as a directory and a file inside it, count their shared mutants twice.
