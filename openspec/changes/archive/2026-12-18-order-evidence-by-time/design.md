## Context

Evidence rows are inserted with `recorded_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')`, except imported rows, which keep the exporter's time. Every reader except `vt history` listed rows by `id DESC` and took the first matching row per check as the latest.

## Decisions

- **Order by recording time.** `readEvidence` and `readManualEvidence` order by `recorded_at DESC, id DESC`. Local rows are inserted in time order, so their order does not change; the ID only breaks ties within one millisecond. This is the order `vt history` and `vt history --trend` already use.
- **Fixed-width timestamps.** Ordering compares text, so bundles must carry the same fixed width vt writes. Import rejects any other form instead of normalizing it, because the timestamp is signed data.
- **Clock skew.** Recording time comes from the machine that ran the check. A machine with a wrong clock can still misorder its records; that is visible in `vt history` and is preferable to letting import order decide.
- **Configuration fingerprints.** Export reads `veritrellis.toml` and the mappings with `git cat-file` at the exported revision, so the manifest describes the configuration the evidence was produced with. A file missing at that revision is an error rather than a silent omission.

## Risks

- Evidence recorded locally after an import but with an earlier clock reading would rank below the import. This needs a clock that moved backwards and is shown in `vt history`.
