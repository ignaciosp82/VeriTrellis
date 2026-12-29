# Physical history layout experiment

[#247](https://github.com/ignaciosp82/VeriTrellis/issues/247) · [Earlier projection measurements](history-benchmark.md#paired-requirement-reads-against-v0120)

## What changes in each scratch database

All layouts retain the same automated evidence IDs, unique evidence UIDs and manual evidence table. Only the automated table and its indexes differ. The modified databases intentionally report schema 16 for this isolated reader experiment. Never use these definitions to modify an existing project.

| Layout | Physical organization | Cost to check |
| --- | --- | --- |
| rowid | Current integer primary key and criterion/time index | A scattered table lookup per matching index entry |
| covering | Extend that index with every projected field and validation input | Duplicates potentially large scan and mutation summaries |
| clustered | WITHOUT ROWID with primary key (criterion, time descending, ID descending) and unique ID | Secondary indexes carry the composite key |
| short | WITHOUT ROWID with primary key (criterion, ID) and unique ID | Explicit time ordering can require a temporary sort |

## Reproduce

On Linux with Python 3.12, Git and Go 1.27.5, run from the repository root on trusted code. Use a local scratch volume with at least 24 GiB free for the two 20M finalists. The full four-layout 20M run needs substantially more. Large runs can take hours. The benchmark creates temporary Git projects and discards them after use.

```bash
set -eu
work=$(mktemp -d)
CGO_ENABLED=0 go build -buildvcs=false -o "$work/vt" ./cmd/vt
PATH="$work:$PATH" python -B scripts/test_benchmark_layouts.py
for scale in 15k 1M; do
  python -B scripts/benchmark_layouts.py "$work/vt" --scale "$scale" > "$work/$scale.json"
done
python -B scripts/benchmark_layouts.py "$work/vt" --scale 20M --finalists > "$work/20M.json"
```

The [generator](../scripts/benchmark_history.py) uses one criterion per requirement, a rotating outcome mix and one manual review per run. Both timestamps are deterministic. Each layout gets one load in its own Python process, with a 64 MiB SQLite cache, explicit automated IDs and a commit per run. Seconds cover the evidence loop, including index maintenance. The database size includes all tables, indexes and unused pages. Compare write timings as single observations. They exclude native evidence capture, random UIDs, compact links and migration. Empty scan and mutation summaries favor the covering index.

The [comparison](../scripts/benchmark_layouts.py) checks generated records, database integrity and foreign keys. Each timed CLI response for BEN-1 must match the rowid output byte for byte. The benchmark rotates every permutation of layouts, with 24 samples per layout and cache state. Cold calls request file eviction using POSIX_FADV_DONTNEED. The kernel can retain cached data. Warm calls follow without eviction. Times include process startup and JSON. Peak RSS is measured separately for the Python writer and one vt child per layout. Small differences may reflect process overhead. Plans come from Python SQLite using equivalent queries, not instrumentation inside Go.

## Results

Linux 6.18.64 amd64 on a shared AMD EPYC 9V74, four CPUs of quota, 32 GiB memory, overlay storage. Python 3.12.14 with SQLite 3.53.1. Same vt binary built from the Go sources at 4352b7f throughout.

| Outcomes | Layout | Cold ms | Warm ms | Load s | DB MiB | Writer peak MiB | Reader peak MiB |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 15k | rowid | 53.78 | 19.61 | 1.11 | 4.09 | 20.52 | 16.77 |
| 15k | covering | 24.70 | 16.04 | 1.40 | 5.98 | 22.14 | 15.89 |
| 15k | clustered | 26.28 | 15.99 | 1.26 | 5.36 | 21.11 | 15.89 |
| 15k | short | 24.16 | 18.16 | 1.25 | 4.13 | 19.89 | 15.77 |
| 1M | rowid | 242.92 | 42.66 | 72.00 | 282.74 | 93.98 | 23.04 |
| 1M | covering | 60.61 | 31.54 | 103.68 | 472.41 | 87.77 | 20.95 |
| 1M | clustered | 60.77 | 35.55 | 99.71 | 431.70 | 83.14 | 21.20 |
| 1M | short | 54.52 | 36.91 | 72.54 | 261.23 | 83.64 | 20.70 |
| 20M | rowid | 766.06 | 64.73 | 1475.15 | 5984.58 | 94.12 | 25.91 |
| 20M | short | 96.76 | 51.80 | 1730.38 | 5308.05 | 84.37 | 23.48 |

Raw results and query plans for [15k](measurements/layout-15k.json), [1M](measurements/layout-1M.json) and [20M](measurements/layout-20M.json).

## Decision

The [native writer follow-up](native-history.md) found slower grouped writes and full validation with the short key. Keep production on schema 16 for now. At 1M its cold median fell 77.6% and the database shrank 7.6% with 0.8% more ingestion time. The baseline also fell below the 250 ms target in this run. At 20M the short key cut cold latency 87.4%, warm latency 20.0% and storage 11.3%, with 17.3% more ingestion time. At 15k it used slightly more space. Both longer alternatives added over 50% storage at 1M and were excluded from the 20M comparison.

The short key lost the ordered index. For a separate warm query selecting IDs for criterion 1 by descending timestamp and ID, Python SQLite used a temporary B-tree. Median time over 25 calls at 20M rose from 0.215 to 0.287 ms. Large per-criterion histories and status queries need dedicated tests. Never infer recording order from IDs.

Before changing the production schema, check these constraints.

- The [batch writer](../internal/project/evidence_batch.go) and [bundle importer](../internal/project/evidence_bundle.go) rely on implicit IDs. WITHOUT ROWID needs explicit transaction-safe allocation. Test competing writers, rollbacks, imported timestamps and integer exhaustion.
- Preserve unique IDs and UIDs, compact group references, per-attempt attribution and corruption checks. Exercise real compact runs including scans, mutations and imported data. Compare history, status, trends and gates.
- Benchmark the native Go writer with representative groups and random UIDs. Measure the additional sorts and the cost of rewriting an existing database, including temporary space and recovery. The simulation cannot establish native throughput or migration safety.
