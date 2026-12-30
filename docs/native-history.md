# Native short-key experiment

[#247](https://github.com/ignaciosp82/VeriTrellis/issues/247) · [Physical layout study](history-layouts.md)

## Isolation and identity

Only builds with the explicit Go tag `vt_history17` use the experimental application ID 0x56545031 and schema 17. Use them only with disposable projects. No migration from or to schema 16 is implemented. Ordinary builds continue to use 0x5654524c and schema 16. Both reject the other format. Package builds and dependency collection clear build tags explicitly. The archive smoke test checks the initialized application ID and version.

The experimental automated table has a primary key of (criterion_id, id) WITHOUT ROWID, a separate unique positive integer ID, a unique evidence UID and no automated time index. Each group reserves contiguous IDs after BEGIN IMMEDIATE. No other writer can allocate from the same maximum before commit or rollback. The importer allocates one ID per new automated record after duplicate detection. Allocation checks the remaining signed 64-bit range. No sequence persists outside the transaction. This assumes append-only evidence and does not guarantee permanent ID retirement after deletion.

Group attribution still uses the UID returned by SQLite. Reads order by recording time with explicit tie breaks. [#253](https://github.com/ignaciosp82/VeriTrellis/issues/253) also applies to ordinary builds. A silently ignored automated or manual insert now aborts the signed import, including earlier rows in the same transaction. The portability fixture verifies retry and duplicate handling.

## Reproduction

Use Linux, Python 3.12, Git, Go 1.27.5 and a local scratch volume. Use a fresh directory per run. Both executables and the benchmark must be built from trusted source. The targeted suite exercises the experimental database. The regular suite covers production migrations, including historical rowid fixtures that cannot be reconstructed by dropping tables from a WITHOUT ROWID database.

```bash
set -eu
export CGO_ENABLED=0
python -B scripts/check_native_history.py
work=$(mktemp -d)
for v in 16 17; do
  tags=
  if [ "$v" = 17 ]; then tags=vt_history17; fi
  go build -tags="$tags" -o "$work/vt$v" ./cmd/vt
  go test -tags="$tags" -c -o "$work/store$v" ./internal/project
  root="$work/$v"
  git init -q "$root"
  mkdir "$root/.veritrellis"
  touch "$root/veritrellis.toml"
  VT_BENCH_HISTORY_MILLION=1 VT_BENCH_HISTORY_EXPORT="$root/.veritrellis/state.db" \
    python -c 'import resource, subprocess, sys
subprocess.run(sys.argv[1:], check=True)
print("Peak KiB", resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss)' \
    "$work/store$v" -test.run='^$' -test.bench="^BenchmarkHistoryStore$/^schema$v$" \
    -test.benchtime=1x -test.benchmem -test.timeout=3h
done
python -B scripts/benchmark_native_history.py "$work/vt16" "$work/16" "$work/vt17" "$work/17" --runs 500
```

For 10,000 outcomes use VT_BENCH_HISTORY_MILLION=0 and --runs 100. The optional export uses a hard link to a closed test database, so its destination must be absent and on the same filesystem as the Go test temporary directory. In export mode the fixture creates one requirement per criterion to isolate the history cost of one requirement. Without export the original benchmark remains unchanged.

## Measurements

The native Go workload uses 500 transactions with 2,000 checks each, a rotating failure, one manual review per transaction and a changed criterion halfway through. It uses real grouped inserts, random UIDs, compact publication, deduplication and link validation. It excludes external command execution and planning. Write time covers the whole loop. Process peak RSS includes setup and validation. Full reads fetch the latest 100 snapshots by known keys. The first uses a new connection without forced eviction.

The separate CLI comparison checks integrity and foreign keys, validates the outcomes, chronological order and per-stream history across builds, then compares every response byte for byte with that build's initial output. Timestamps differ between builds. Cold pairs request advisory file eviction before each command. Warm pairs follow without eviction. The binaries alternate order within pairs.

[Raw samples and Go benchmark output](measurements/native-history.json) use schema 16 first in each pair. The runner was Linux amd64, Go 1.27.5, AMD EPYC 9V74, four CPUs of quota and 32 GiB memory. The initial million-outcome run started with 17 and overlapped other builds. The repeat started with 16 and ran without other project jobs. The 10k run is a smoke test. Timings are observations on shared infrastructure.

| Run | Schema | Write s | DB bytes | Peak KiB | Cold ms | Warm ms | Latest 100 first / repeat ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 10k | 16 | 4.92 | 6234112 | 26380 | 56.95 | 17.82 | 513 / 518 |
| 10k | 17 | 2.96 | 6549504 | 25252 | 25.83 | 16.59 | 625 / 465 |
| 1M | 16 | 237.83 | 570281984 | 87652 | 238.98 | 30.47 | 8777 / 7450 |
| 1M | 17 | 324.72 | 569741312 | 88904 | 53.69 | 32.72 | 10404 / 10189 |
| 1M repeat | 16 | 222.08 | 570265600 | 89272 | 296.75 | 33.70 | 6461 / 6845 |
| 1M repeat | 17 | 285.18 | 569688064 | 87336 | 69.60 | 30.86 | 10110 / 10672 |

## Decision

**Keep schema 16 in production.** Cold requirement reads improved by 76–78% at one million outcomes. Writes took 28–37% longer and repeated full snapshot validation took 37–56% longer. The file size difference was about 0.1%. Warm read and peak memory differences changed direction between runs.

Python SQLite query plans on the repeat fixtures showed direct integer primary key lookups for the two evidence joins in compact validation on schema 16. Schema 17 used the secondary ID index for both. Listing evidence by time also used a temporary sort on schema 17. These plans suggest where to profile next. They do not measure each operation's contribution. Investigate compact validation under [#249](https://github.com/ignaciosp82/VeriTrellis/issues/249) before revisiting a migration. No recovery or upgrade claim follows from testing fresh databases.

## Reassessment after grouped capture and link changes

The [paired replay and grouped write measurements](history-benchmark.md#grouped-writes-and-link-validation-248-249-247)
retain schema 16 as the default. At 8,000 cases the short-key build used
1% less peak RSS but took 15% longer to write. Its repeated full read took
6,147 ms compared with 3,969 ms on schema 16. The earlier locality result
alone does not justify a migration.
