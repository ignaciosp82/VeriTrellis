## Decisions

- Generate both formats from the same model and SQLite read snapshot.
  Reuse the status and revision comparison logic.
- Show evidence by criterion and distinguish evidence used in current
  status from historical evidence. Include original source references.
- Use the comparison base rules of `vt diff`. If no default base can be
  compared, report the reason and keep status and evidence available.
- Write the requested format to stdout. Report generation never executes
  test profiles and does not change locally stored evidence.
