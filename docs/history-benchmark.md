# SQLite history measurements

[#157](https://github.com/ignaciosp82/VeriTrellis/issues/157) · [Calibration targets](../DESIGN.md) · [Storage limits and recovery](data-model.md#fact-storage-and-accounting)

See the [physical layout comparison](history-layouts.md) for the read, write, memory and storage costs of alternative indexes and primary keys.

## History budgets

At one million outcomes, target under 250 ms for one requirement and under 500 ms for an interactive summary of the latest 100 run headers. Full reconstruction and validation of 100 snapshots with 200,000 outcomes targets under 3 seconds, ideally under 2 seconds. For #249 both first and repeat must clear 3 seconds in all four candidate processes. Earlier sections retain the original 500 ms full-read calibration and its misses. See [the final comparison](#batch-link-validation) for results.

## Reproduction

Run from the repository root on Linux with Go, Git and Python 3.12. Use trusted binaries and a local scratch volume with at least 12 GiB free for the largest sample. Each invocation creates a temporary project. A failure exits nonzero. Discard partial timing output and check free space, schema numbers and the failing assertion before retrying. An interrupted process can leave temporary files behind. Keep these opt-in loads outside routine CI.

```sh
work=$(mktemp -d)
mkdir "$work/legacy"
git archive 258382a | tar -x -C "$work/legacy"
(cd "$work/legacy" && go build -buildvcs=false -o "$work/base" ./cmd/vt)
go build -buildvcs=false -o "$work/current" ./cmd/vt
for scale in 20M 1M 15k; do
  python -B scripts/benchmark_history.py "$work/base" "$work/current" --scale "$scale" || exit 1
done
go test -c -o "$work/storage.test" ./internal/project
for schema in 12 16; do
  python -c 'import resource, subprocess, sys
subprocess.run(sys.argv[1:], check=True)
print("Peak KiB", resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss)' "$work/storage.test" -test.run='^$' -test.bench="^BenchmarkHistoryStore$/^schema${schema}$" -test.benchtime=1x -test.benchmem -test.timeout=3h
done
```

Set `VT_BENCH_HISTORY_MILLION=1` for the larger native run. Use one process per schema to separate peak RSS. The Go benchmark reports nanoseconds per **whole write workload**, excluding setup and validation. Its allocation count includes memory that has already been reclaimed. Linux peak RSS uses the maximum resident size reported at process exit.

## Migration workload

The current script compares schemas 12 and 16. For the original measurements use the script and tests at `e6adaab`. Baseline `258382a` (schema 12) and candidate `fcfa133` (schema 15). Linux 6.18.64 amd64, AMD EPYC 9V74, four CPU quota, 32 GiB memory limit, overlay filesystem, Go 1.27.5, Python 3.12.14 and SQLite 3.53.1 for fixture generation. Shared cloud hardware. The large workloads overlapped and their timings include resource contention.

The [scale script](../scripts/benchmark_history.py) seeds one criterion per requirement, a rotating mix of five outcomes and one manual review per run. It commits each run separately with Python SQLite and a 64 MiB cache. Load time includes index maintenance and commits. This measures fixture ingestion, not the native writer. The candidate runs `vt init` on the same file. Migration leaves legacy evidence unlinked. File sizes include indexes, free pages and the compatibility tables.

For each layout, check automated row count, UID, criterion, duration and outcome against the generator. Compare the complete parsed JSON from `vt history --format json BEN-1` on every read, including manual reviews. Report the first call after advisory Linux `POSIX_FADV_DONTNEED` on the database file and the median of five subsequent calls. Each starts a new process and SQLite connection. Cold here means a requested file cache eviction. Kernel, executable and device caches can remain warm. Peak memory is the larger of the parent and largest child high-water marks, not a simultaneous sum.

## Native publication

The [Go workload](../internal/project/history_benchmark_test.go) uses the same compatibility inserts in both layouts and the production capture, storage and linking path in schema 15. One transaction per run includes a manual review and a rotating failure. A criterion changes halfway through. The workload skips command execution, planning, Git and network activity. Schema 12 is reconstructed by dropping additive structures and vacuuming. Timings for the latest 100 snapshots use known keys in reverse order, full decoding and validation, first on a new connection and then again without eviction. Legacy rows have no corresponding run keys.

## Decision parity

```sh
go test -count=1 ./cmd/vt -run '^TestHistoryQueryParity$'
go test -count=1 ./internal/project -run '^TestHistoryStorageWorkload$'
```

[The CLI fixture](../cmd/vt/history_parity_test.go) compares the current linked layout, recovered schema 12 and the re-upgraded layout. It exercises two revisions, a failed retry, successful attempts and manual reviews. Compare history, status, trends and flaky groups byte for byte. Compare passing, failing and indeterminate gates in text and JSON, including error status, excluding only the validated evaluation timestamp. These semantic checks run on a small controlled project. The scale run checks individual outcomes and one requirement, without running a global gate over 20 million records.

## Results on 2026-12-28

The migration workload completed all three sizes. Times below include one CLI launch per read. Each cell with two measurements gives schema 12 followed by schema 15.

| Automated outcomes | Checks × runs | Load (s) | Upgrade (ms) | Database (bytes) | Peak (KiB) | First read (ms) | Warm median (ms) |
| --- | --- | ---: | ---: | --- | ---: | --- | --- |
| 15,000 | 150 × 100 | 1.47 | 27.8 | 4,218,880 → 4,263,936 | 18,412 | 268.7 → 60.5 | 33.6 → 28.2 |
| 1,000,000 | 2,000 × 500 | 99.17 | 41.2 | 296,407,040 → 296,452,096 | 92,928 | 318.8 → 346.2 | 169.3 → 85.8 |
| 20,000,000 | 20,000 × 1,000 | 1,766.75 | 45.2 | 6,275,223,552 → 6,275,268,608 | 93,184 | 3,143.5 → 959.7 | 87.5 → 216.9 |

There were no mismatches. For 20M, the initial run checked manual counts and CLI JSON on both layouts. A separate read of the upgraded fixture checked all 1,000 reviews and zero fabricated links. These additional checks are now in the script. The identical 45,056-byte increase at each size reflects additive schema structures. Legacy rows are never recompressed.

**One requirement at 1M, below 250 ms.** Warm passed, first read missed on both binaries. The first call touches scattered evidence pages after a file eviction request. At 1M the command returns 500 automated attempts and 500 reviews. At 20M it returns 1,000 of each.

**Existing command slowdown below 10%.** The 20M warm median missed by a wide margin (+148%). The upgraded query reads a compatibility view with an optional link join. Cache state, filesystem contention and process startup also vary. Five samples on a shared host cannot assign the regression to a specific cause. Repeat on dedicated hardware before extrapolating. No other CLI latency is inferred from this sample.

### Native costs and release review

| Outcomes | Schema | Write seconds | Database bytes | Peak KiB | Latest 100 first / repeat (ms) |
| --- | ---: | ---: | ---: | ---: | --- |
| 100 × 100 | 12 | 3.175 | 5,050,368 | 23,692 | unavailable |
| 100 × 100 | 15 | 12.627 | 29,507,584 | 26,616 | 636 / 647 |
| 2,000 × 500 | 12 | 348.18 | 514,785,280 | 26,064 | unavailable |
| 2,000 × 500 | 15 | 11,449.46 | 2,824,994,816 | 43,480 | 18,707 / 14,295 |

The 10k sample ran separately after the scale tests. The 1M schema 15 load overlapped the migration workload at the start. The million-outcome benchmark used the baseline writer before adding the affected-row check for links. The 10k rerun includes that fix. Each timing is one sample. These stress groups are larger than typical CLI groups. Neither timing predicts total test suite runtime.

- **10k writes below two seconds.** Both missed, with schema 15 about four times slower. A separate CPU profile of the 10k benchmark including reads attributed 32% of samples cumulatively to storing normalized runs and 5% to inserting links. Definition comparisons, associations and secondary indexes add work even when payloads repeat.
- **Latest 100 below 500 ms at 1M.** Missed. Fully validating 200,000 outcomes on repeat took 14.3 seconds. A summary read would require a separate benchmark and integrity contract.
- **50% storage reduction on repetitive data.** At 1M, reuse saved 669,755,633 bytes and compression saved 124,161,363 of 1,559,744,888 logical bytes (50.9% combined). The whole database missed the target. It grew 5.49 times because the compatibility rows remain alongside facts, definitions, links and indexes. At 10k the savings were 6,651,833 and 1,544,875 of 15,618,979 logical bytes respectively.
- **Correctness.** Counts, generated outcomes, links and snapshot checks passed. Fault injection identified a missing affected-row check for a required link. The regression test now verifies rollback when SQLite ignores that insert. Remote synchronization and unchanged-object transfer are outside the local provider. These benchmarks do not test transport, duplicate bundle imports or power loss.

Track the release decision and repeat measurements in [#242](https://github.com/ignaciosp82/VeriTrellis/issues/242). Preserve atomicity and query parity when tuning the writer.

## Schema 16 follow-up

[#242](https://github.com/ignaciosp82/VeriTrellis/issues/242) changes the layout of new captures. [Storage details](data-model.md#compact-capture-in-schema-16) describe the two paths. Earlier files keep their original history. The data below refers to new writes, without repacking existing runs.

### Native storage

Use the reproduction commands above. For the schema 15 baseline use the test binary built at `e6adaab`. The current benchmark uses the batched production writer for schema 16 and the original single-row writer for schema 12. The larger case uses 500 large single-process transactions. It is a stress test. Ordinary Go verification can split into smaller processes. The previous 1M result overlapped another load. These measurements describe the fixtures on this host and are not an end-to-end CLI speed guarantee.

| 1M automated observations plus 500 reviews | Schema 15 | Schema 16 |
| --- | ---: | ---: |
| Write time | 11,449.46 s | 291.16 s |
| Database size | 2,824,994,816 B | 569,380,864 B |
| Peak RSS | 43,480 KiB | 87,164 KiB |
| Last 100 complete runs, first | 18.707 s | 6.693 s |
| Last 100 complete runs, repeat | 14.295 s | 6.447 s |

A template reference replaces repeated per-definition links. Integer evidence links reduce UID index writes. On this fixture reuse saved 1,398,610,590 of 1,448,352,889 logical bytes and compression saved a further 25,366,857 bytes. Whole-file size fell 79.8% from schema 15. It remains 10.6% above schema 12, which only stored the evidence projection. The 50% reduction target passes against schema 15 and misses against schema 12.

The initial schema 16 experiment with a 32 MiB page cache and separate decoding per run took 379.20 s to write, peaked at 120,520 KiB and took 15.970 s on the repeated read. The final pass requested 16 MiB for large writes. At that revision consecutive reads reused the decoded template but transferred its bytes each time. See the later section on isolated replay. The 500 ms read goal remains unmet for 200,000 fully reconstructed observations. A summary would answer a different question.

### Multiple processes

Run `go test ./internal/project -run '^TestHistoryMultiGroup$' -bench '^BenchmarkHistoryMultiGroup$' -benchtime=10x -benchmem`. The fixture selects two groups of 32 among 1,000 active criteria and retries ten times per database. Three alternating samples per layout gave median times of 313.87 ms and 198.17 ms per invocation, and median sizes of 4,231,168 and 2,666,496 bytes for schemas 15 and 16. The baseline used the same fixture with the original evidence insert from executeGroup. After splitting catalog and selection bindings, two further ten-retry samples took 205 and 215 ms per invocation and occupied 2,678,784 and 2,666,496 bytes. The smoke test checks the partial snapshot, completed invocation, changed selection and corrupt shared catalog. Smaller groups can still pay for separate commits and repeated manifest checks.

### Repeated 10k writes

Three runs per binary in order 15, 16, 16, 15, 15, 16 gave median write times of 10.025 s and 3.042 s, with median database sizes of 29,556,736 and 6,205,440 bytes. The two-second write target remains unmet at the median. Individual schema 16 timings varied from 1.407 to 3.379 seconds. Use a dedicated machine for threshold enforcement.

### Schema 16 migration and release review

Repeated the Linux scale script with baseline `258382a` and the schema 16 reader. The catalog split affects new writes only. The same fixture sizes, CLI launch method, advisory eviction and five-sample medians apply. All generated outcome checks and history comparisons passed. Schema 16 added 65,536 bytes per database.

| Outcomes | Load (s) | Upgrade (ms) | Peak (KiB) | First read 12 → 16 (ms) | Warm median 12 → 16 (ms) |
| --- | ---: | ---: | ---: | ---: | ---: |
| 15k | 0.89 | 43.8 | 18,076 | 52.1 → 60.6 | 26.2 → 28.0 |
| 1M | 71.69 | 23.3 | 92,928 | 243.9 → 256.1 | 40.9 → 43.3 |
| 20M | 1,594.32 | 36.1 | 96,252 | 812.3 → 697.6 | 83.0 → 77.3 |

The earlier 20M warm slowdown did not recur. SQLite 3.53.1 query plans on a schema 15 fixture used the criterion-time index for both the view and direct evidence queries, with no extra link lookup in that projection. The old timing alone cannot establish a join penalty. Schema 16 avoids that view for plain evidence reads. All three warm medians stayed within the 10% slowdown budget. The 1M first read missed 250 ms by 6.1 ms, and the 15k first read slowed by 16%. First-read timings are single samples.

**Decision.** Accept schema 16 for release-candidate testing. Keep full validation and transactional publication. Report the remaining cold-read, full-snapshot, memory and write costs alongside the improvements. The calibration goals are not guaranteed latencies. Existing files will not shrink automatically.

## Paired requirement reads against v0.12.0

[#247](https://github.com/ignaciosp82/VeriTrellis/issues/247) · [Raw timings and runner metadata](history-reads-247.json)

For schema 11 and later, `vt history <id>` reads a small requirement header and two streams of evidence. The SQLite plans on the 15k and 1M fixtures used the requirement/criterion and criterion/time indexes. Full traceability details still use the original reader. The new path avoids collecting bodies, execution contexts and manual descriptions. It retains summary decoding and numeric and identity checks. No extra index, write work or database migration is required.

Median wall time in milliseconds for the whole CLI call, including JSON output. Each row pools three series of 12 cold and 20 warm pairs per binary. A negative change means a shorter time.

| Outcomes | Cold v0.12.0 | Cold #247 | Change | Warm v0.12.0 | Warm #247 | Change |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 15k | 64.55 | 56.78 | −12.0% | 23.21 | 23.66 | +2.0% |
| 1M | 310.88 | 276.05 | −11.2% | 62.40 | 57.23 | −8.3% |
| 20M | 976.06 | 1003.93 | +2.9% | 97.97 | 79.79 | −18.6% |

**The 250 ms cold target at 1M remains open.** Candidate cold medians there were 224, 340 and 276 ms. The 20M cold direction changed between series. In a separate Linux trace at 20M the baseline issued 2,093 pread64 calls and the candidate 2,094. Narrower columns reduce materialization but still require scattered table pages. Avoid attributing the entire timing difference to the code on a shared runner. All pooled warm slowdowns stayed below 10%.

### Reproduce a paired series

Use the reproduction environment above. Build the schema 12 seeder from 258382a, the reference from v0.12.0 and the candidate from this checkout with Go 1.27.5, CGO disabled and `-buildvcs=false`. The measurements used Linux amd64, four CPUs of quota, 32 GiB memory, overlay storage and Python SQLite 3.53.1.

```bash
set -eu
export CGO_ENABLED=0
work=$(mktemp -d)
for ref in 258382a v0.12.0; do
  mkdir "$work/$ref"
  git archive "$ref" | tar -x -C "$work/$ref"
  (cd "$work/$ref" && go build -buildvcs=false -o "$work/$ref/vt" ./cmd/vt)
done
go build -buildvcs=false -o "$work/current" ./cmd/vt
for scale in 15k 1M 20M; do
  python -B scripts/benchmark_history.py "$work/258382a/vt" "$work/current" \
    --reference "$work/v0.12.0/vt" --scale "$scale" > "$work/$scale.json"
done
```

The optional reference must read schema 16. The script compares parsed JSON with the legacy response on every call. It alternates which binary starts each pair and requests file eviction before each cold call. For the published series we prepared and validated all three databases first, then reused each upgraded file for three calls to `paired_reads` without concurrent ingestion. The first series ran in ascending scale order and the next two in descending order. These fixtures contain migrated evidence. See `TestHistoryQueryParity` for linked and legacy semantics, `TestCompactGroupAudit` for compact and legacy retries, and `TestRequirementHistoryProjection` for malformed records and schema boundaries.

## Sequential snapshot validation (#249)

Use the schema 16 million-outcome export in [the native fixture instructions](native-history.md#reproduction).
Keep the same closed file for both binaries. Copy only the replay harness into
a clean v0.12.0 tree. Run from the repository root with `work` pointing to
the fixture directory.

```bash
set -eu
export CGO_ENABLED=0 VT_BENCH_REPLAY="$work/16/.veritrellis/state.db"
base=$(mktemp -d)
git archive v0.12.0 | tar -x -C "$base"
git show 52b35c1:internal/project/history_replay_test.go > "$base/internal/project/history_replay_test.go"
(cd "$base" && go test -buildvcs=false -c -o "$work/baseline" ./internal/project)
go test -buildvcs=false -c -o "$work/head" ./internal/project
for bin in baseline head head baseline baseline head; do
  echo "$bin"
  python3 -c 'import resource,subprocess,sys
subprocess.run(sys.argv[1:], check=True)
print("Peak KiB", resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss)' \
    "$work/$bin" -test.run='^$' -test.bench=SnapshotReplay -test.benchtime=1x -test.benchmem
done
```

Each process discovers the latest 100 sequentially inserted group keys outside
the timer. Each pass opens a new connection, visits 200,000 outcomes in a
single read transaction and closes the connection. First means first in that
process. OS pages were not evicted. Allocation totals cover both passes.
Peak RSS covers the whole process. This fixture has a stable template across
the last 100 runs. Alternating templates and isolated reads cannot expect the
same benefit.

The baseline CPU profile attributed 25% cumulatively to model validation and
19% to compact link validation. The reader now reuses the validated selection
for one template and avoids an extra copy of transient SQL blobs. It still
hashes the bytes and checks each run, observation and database link. Link
validation accounted for about 35% of candidate CPU samples. Profiles were
collected separately from the timing runs.

Linux 6.18.64 amd64, AMD EPYC 9V74, four CPUs, 32 GiB memory limit,
overlay filesystem, Go 1.27.5, CGO disabled. Three pairs in execution order.

| Binary | First ms | Repeat ms | Allocated bytes | Allocations | Peak KiB |
|---|---:|---:|---:|---:|---:|
| v0.12.0 | 7136 | 8381 | 3748877712 | 20991848 | 51104 |
| Candidate | 3481 | 4066 | 1634313240 | 7897583 | 47552 |
| Candidate | 3995 | 3938 | 1633932088 | 7897491 | 47264 |
| v0.12.0 | 7225 | 6917 | 3748913752 | 20991869 | 51244 |
| v0.12.0 | 6588 | 6666 | 3748909240 | 20991905 | 51572 |
| Candidate | 3860 | 3413 | 1634260264 | 7897589 | 47672 |

Median first and repeated times fell from 7136 and 6917 ms to 3860 and
3938 ms respectively. Both still miss 500 ms. Allocated bytes fell by
56%, while median peak RSS fell by only 7%. These measurements say nothing
about peak memory during grouped writes.

## Grouped writes and link validation (#248, #249, #247)

Run `python3 -B scripts/benchmark_group_memory.py` from the repository root
with the v0.12.0 tag available. Linux 6.18.64 amd64, AMD EPYC 9V74, four
CPUs, 32 GiB memory limit, overlay filesystem, Go 1.27.5, CGO disabled.
The script adds the same write-only benchmark and post-write count checks
to a temporary v0.12.0 checkout. Each process writes five complete groups
with a rotating failure and one manual record per group. It verifies
evidence attribution, failure counts, manual records, groups and links.
RSS includes setup and the final SQL checks. The benchmark timer and Go
allocation counters cover the five writes, excluding snapshot reconstruction.
This measures storage, excluding external test processes.

Medians of three runs in rotated order. The final column lists all three
process peaks in execution order for that configuration.

| Cases/group | Binary | Peak KiB | Bytes allocated | Allocations | Write ms | Peaks KiB |
|---:|---|---:|---:|---:|---:|---|
| 512 | baseline | 32364 | 61591760 | 325763 | 358 | [32364, 31112, 32580] |
| 512 | candidate | 28356 | 24922864 | 176541 | 190 | [27728, 28448, 28356] |
| 512 | prototype | 28716 | 25200736 | 178937 | 366 | [28952, 28280, 28716] |
| 2000 | baseline | 67404 | 233036616 | 1268293 | 1325 | [70236, 67404, 67056] |
| 2000 | candidate | 60296 | 84837632 | 687130 | 975 | [61104, 60296, 55836] |
| 2000 | prototype | 57608 | 85639000 | 697250 | 1274 | [57280, 57608, 57948] |
| 8000 | baseline | 179804 | 915500296 | 5067592 | 5342 | [187776, 177304, 179804] |
| 8000 | candidate | 138756 | 325654664 | 2745149 | 3752 | [138756, 138736, 141788] |
| 8000 | prototype | 137196 | 329042920 | 2786400 | 4325 | [137196, 128844, 142636] |

Baseline is v0.12.0. Candidate is schema 16 and prototype uses the same
source with `vt_history17`. At 8,000 cases the candidate cuts peak RSS by
23% and cumulative allocation by 64% versus baseline. Pre-sizing trades
possible spare capacity on highly shared groups for fewer growing maps.
The default Go encoder streams the template into a size-limited writer.
The optional nojsonv2 build retains the previous marshaler. Both must produce
the same manifest bytes. These figures do not predict end-to-end CLI latency.

### Full snapshot replay

Follow the sequential replay procedure above with the native million-outcome
exports for both schemas. Build each of ca7edba and the candidate twice,
once normally for schema 16 and once with `-tags=vt_history17` for schema 17.
Use the same file per layout across binaries. In each round run old 16,
new 16, new 17, old 17. Reverse the order in round two. An exploratory
series with overlapping compilation was discarded and all pairs rerun.

| Build | Median first ms | Median repeat ms | Median bytes | Median allocations | First/repeat ms by round |
|---|---:|---:|---:|---:|---|
| before16 | 4507 | 4049 | 1634702000 | 7897628 | 4507/5098, 3558/3477, 4712/4049 |
| final16 | 3876 | 3969 | 1548904448 | 4199275 | 4205/4531, 3661/3448, 3876/3969 |
| final17 | 6256 | 6147 | 1549629648 | 4199503 | 6256/6057, 7251/6264, 5748/6147 |
| before17 | 6554 | 6118 | 1635216224 | 7897748 | 6554/6118, 6854/6265, 6218/6015 |

Before is ca7edba and final includes both grouped capture and link changes.
Schema 16 allocations for the two passes fell 47%. The SQL reader reuses
scan destinations and avoids a second UID lookup for self-links. The median
repeat time improved by just 2% amid substantial variation. The schema 17
repeat median increased slightly. Neither layout meets 500 ms. Retain schema
16 given the slower full reads and writes on 17. This experiment does not
remeasure single-requirement latency.

### Positional replay (#249)

Requirement history already projects evidence rows. Storage diagnostics read
headers and storage metadata. Neither uses the full sequential visitor.
Introducing another summary interface would not optimize these consumers or
meet the complete snapshot target. Instead, the reader indexes the first
result position for each selector after a full successful validation.
Repeated templates avoid reconstructing ownership, observation and evidence
validation maps. Every returned model still has independently owned collections.
Changing templates or reading a single snapshot still takes the full path.

Same schema 16 million-outcome export, host and sequential replay procedure as
above, comparing e133651 with the positional reader in alternating order.
Each row covers 100 snapshots twice. Allocation totals include both passes.

| Reader | First ms | Repeat ms | Allocated bytes | Allocations |
|---|---:|---:|---:|---:|
| e133651 | 5358 | 3641 | 1548239104 | 4199206 |
| Positional | 3330 | 3364 | 1334468272 | 4192146 |
| Positional | 3308 | 3501 | 1334340384 | 4192137 |
| e133651 | 4201 | 2867 | 1548333504 | 4199145 |
| e133651 | 4157 | 4007 | 1548318344 | 4199128 |
| Positional | 3552 | 3826 | 1334175104 | 4192055 |

Median allocated bytes fell 14%. Median first and repeat times fell from
4201/3641 ms to 3330/3501 ms. The repeated times overlap and one pair
regressed. Neither pass meets 500 ms. These are storage measurements,
not an estimate of CLI speedup.

### Snapshot SQL and column transfer (#249)

Use the same schema 16 million-outcome file and runner as positional replay.
Build the benchmark at aa6d908 (base), with just the outer payload size
expression changed to `octet_length(payload)` (simple), and with the byte
checks in each branch of the compound query (direct, retained). No change to
how often digests are computed. Each unprofiled process makes two passes.
The test cases preceding the runs used separate disposable databases.

| Round | Order | Base first/repeat ms | Simple first/repeat ms | Direct first/repeat ms |
|---|---|---:|---:|---:|
| 1 | base, simple, direct | 3712/5202 | 4392/3943 | 3659/3682 |
| 2 | direct, simple, base | 4597/4184 | 4841/3907 | 4693/4922 |
| 3 | simple, base, direct | 3632/3948 | 3757/3780 | 3422/3118 |
| Median | | 3712/4184 | 4392/3907 | 3659/3682 |

Direct reduced median repeated time by 12% while the first pass changed
little. Round two regressed. All variants allocated about 1.33 GB across
both passes and missed 500 ms. The SQL change targets intermediate SQLite
work. The driver still transfers the complete verified payload on every read.

For CPU attribution run the following separately on both compiled test
binaries, using the current script for both. Set `VT_BENCH_REPLAY` as in the
sequential replay instructions. Use distinct scratch paths per binary.

```bash
work=$(mktemp -d)
CGO_ENABLED=0 go test -buildvcs=false -c -o "$work/store" ./internal/project
"$work/store" -test.run='^$' -test.bench=SnapshotReplay -test.benchtime=3x \
  -test.benchmem -test.cpuprofile="$work/cpu" -test.memprofile="$work/mem"
python3 -B scripts/profile_snapshot.py "$work/store" "$work/cpu"
go tool pprof -top -alloc_space "$work/store" "$work/mem"
python3 -B scripts/test_profile_snapshot.py
```

The script partitions Go 1.27.5 pprof traces by stack, charging a sample
once. Percentages include benchmark calibration, runtime and background
work. SQLite step includes engine execution and internal copying. Column
transfer covers Rows.Scan and driver conversion, including copies. These
are sampled CPU shares across a process, not elapsed times per operation.
Outside snapshot includes concurrent garbage collection. Stack names depend
on the Go and modernc.org/sqlite versions. Recheck them when upgrading.

| CPU sample group | Base | Direct |
|---|---:|---:|
| Record SQLite step | 19.0% | 8.6% |
| Link SQLite step | 15.4% | 16.9% |
| Record column transfer | 3.0% | 3.5% |
| Link column transfer | 4.6% | 5.1% |
| Other SQL overhead | 4.3% | 4.7% |
| Header | 1.0% | 1.2% |
| Record decoding and other | 12.7% | 15.5% |
| Model reconstruction | 3.4% | 4.6% |
| Link validation in Go | 11.8% | 13.8% |
| Outside snapshot | 24.9% | 26.1% |

Total sampled CPU was 38.40 s for base and 39.28 s for direct. Record
stepping fell from 7.30 s to 3.39 s, but other costs varied enough to
offset that gain in the profiled pair. The profiled repeat was slower
(4101 vs 3697 ms). Do not assume a consistent end-to-end speedup.
Driver BLOB copies still accounted for 47% of sampled allocation bytes
in direct. For the latest 100 group keys, summing stored payload lengths
after joining history_run_definition to history_definition found one
distinct template ID, referenced 100 times (314,407,200 bytes per pass).
The 100 history_fact payloads totaled 3,734,675 bytes. Thus 98.8% of
projected payload bytes repeat one template. This is logical transfer
volume, not physical disk traffic. Any reuse must still detect changed bytes.

### Isolated replay (#249)

Use the same schema 16 million-outcome export on Linux 6.18.64 amd64,
AMD EPYC 9V74, four CPUs, 32 GiB memory limit, overlay filesystem and
Go 1.27.5. Build each revision with its own harness. The sequential visitor
now opens its own read transaction and checks the database version. Both
timers include opening and closing the connection and transaction. Each
process visits the latest 100 groups twice. No OS cache eviction.

```bash
set -eu
export CGO_ENABLED=0 VT_BENCH_REPLAY="$work/16/.veritrellis/state.db"
d=$(mktemp -d)
mkdir "$d/base"
git archive 52b35c1 | tar -x -C "$d/base"
(cd "$d/base" && go test -buildvcs=false -c -o "$d/old" ./internal/project)
go test -buildvcs=false -c -o "$d/new" ./internal/project
for bin in old new new old old new new old; do
  echo "$bin"
  "$d/$bin" -test.run='^$' -test.bench=SnapshotReplay -test.benchtime=1x -test.benchmem
done
"$d/new" -test.run='^$' -test.bench=SnapshotReplay -test.benchtime=1x -test.memprofile="$d/mem"
go tool pprof -top -alloc_space "$d/new" "$d/mem"
```

| Round | Old first/repeat ms | New first/repeat ms | Old bytes allocated | New bytes allocated |
|---|---:|---:|---:|---:|
| 1 | 3240/3398 | 2846/2906 | 1334326640 | 710788744 |
| 2 | 3574/3284 | 3845/3669 | 1334064248 | 710967304 |
| 3 | 3731/3269 | 3120/2797 | 1334101488 | 710499416 |
| 4 | 3207/3053 | 2837/2260 | 1334349800 | 710587128 |

Median first/repeat times fell from 3407/3276.5 to 2983/2851.5 ms.
The second pair regressed. Neither pass meets 500 ms. Allocated bytes
across both passes fell 47% but allocation counts remained near 4.19 million.
The separate allocation profile attributed 1.6% of bytes to driver BLOB
copies. The previous profile attributed 47% to them.

On this stable fixture one pass now transfers one 3,144,072-byte template
plus 3,734,675 bytes of facts instead of 100 copies of that template.
This excludes metadata and link columns. Disk reads and peak RSS are
different measures. Alternating templates cannot benefit from the single
entry cache. The optimization applies to full sequential visits. Ordinary
requirement history already has its own projection.

A two-connection WAL regression fixture commits a same-length corruption
during a visit. The current reader sees its original snapshot and the next
transaction detects the change. Production journal settings are unchanged.

### Batch link validation

Use the isolated replay procedure above with 9271c15 as the old revision.
Both binaries use the same million-outcome schema 16 file, four CPU quota,
32 GiB memory limit, AMD EPYC 9V74, Linux amd64, Go 1.27.5, CGO disabled.
Use four alternating pairs in order AB, BA, AB, BA. No OS page eviction.
Key discovery is outside the full-read timer. Every visit verifies all
200,000 outcomes and their links before exposing complete models.

| Pair | Old first/repeat ms | New first/repeat ms |
|---|---:|---:|
| 1 | 2415/2524 | 2285/2834 |
| 2 | 2292/2011 | 2128/2248 |
| 3 | 2852/2739 | 2142/2491 |
| 4 | 2376/3131 | 2428/2558 |
| Median | 2395.5/2631.5 | 2213.5/2524.5 |

All eight candidate passes met three seconds. None met two seconds.
Two repeated reads regressed. Allocated bytes were about 711 MB per pair
of passes in either binary. This calibrates a fixture, not a latency guarantee.

SQLite already reads links by process. The candidate prepares one batch of
expected attribution fields per verified template and uses SQLite byte
length checks without BLOB casts. A matching UID allows comparison by
position. Reordered rows use identity lookups. The batch reserves about
250 KiB for 2,000 checks on amd64. In separate one-iteration CPU profiles
the Go link checks fell from 17.8% to 5.4% of samples. SQLite link stepping
remained substantial (23.4% and 22.7%). The timings include both changes.

For the other workloads use the same export and candidate test binary.
Run four separate processes per measurement without evicting OS pages.

```bash
for i in 1 2 3 4; do
  "$d/new" -test.run='^$' -test.bench=RunHeaders -test.benchtime=1x
done
CGO_ENABLED=0 go build -o "$d/vt" ./cmd/vt
PYTHONPATH=scripts python3 -B - "$d/vt" "$work/16" <<'PY'
from pathlib import Path
import sys
import benchmark_native_history as bench
for _ in range(4):
    output, ms = bench.read(sys.argv[1], Path(sys.argv[2]), False)
    bench.normalized(output, 500)
    print(ms)
PY
```

The header microbenchmark took 19.82, 15.96, 15.84 and 21.87 ms.
It discovers the latest 100 sequentially inserted compact groups, verifies
header checksums and checks scope, completion and timing. It excludes
payload validation, outcomes, rendering and CLI startup. No summary command
was added. The single-requirement CLI query took 244.94, 40.16, 31.40 and
34.16 ms including startup and JSON output for 500 automatic and 500 manual
records. The first run was near the limit. These runs do not settle #247,
which studies cold reads.

## Cold read review after snapshot hardening

[#247](https://github.com/ignaciosp82/VeriTrellis/issues/247) · [Raw samples](history-reads-247-review.json)

Compare v0.12.0 with f572143 using the paired procedure above. The
requirement projection is unchanged since the previous calibration. The
new snapshot and import checks do not run in this CLI path. The table
reports pooled medians in milliseconds for the whole command, including
JSON. Each binary ran 36 cold and 60 warm calls at each scale.

| Outcomes | Cold baseline | Cold current | Change | Warm baseline | Warm current | Change |
|---|---:|---:|---:|---:|---:|---:|
| 15k | 57.88 | 61.46 | +6.2% | 17.68 | 17.39 | −1.6% |
| 1M | 261.51 | 240.54 | −8.0% | 40.99 | 35.70 | −12.9% |
| 20M | 677.74 | 724.48 | +6.9% | 68.77 | 57.68 | −16.1% |

The 1M cold medians were 229.94, 269.91 and 243.91 ms. The pooled
median meets 250 ms, but one series missed and both other cold scales
regressed. The 20M direction has varied between studies. Retain schema 16.
Do not infer a consistent cold speedup or a change to the query plan.

Linux 6.18.64, AMD EPYC 9V74, four CPUs of quota, 32 GiB memory limit,
overlay filesystem, Python 3.12.14 and Go 1.27.5 with CGO disabled. We
copied the three previously upgraded disposable databases and assigned
the manual rows the same distinct UID prefix now used by the fixture
generator. This avoids collisions with automated IDs. After an exploratory
run, three isolated series ran in ascending, descending and ascending order.
For each series and scale we checked the expected entry count against the
v0.12.0 response and compared every parsed response to it using paired_reads.
All 576 timed comparisons passed. File eviction requests remain advisory.

The scale files contain migrated rows. TestCompactGroupAudit separately
creates two real compact attempts with a missing observation and a shared
result. It checks JSON byte for byte against the same evidence after removing
the additive tables in the disposable database and again after upgrading.

## Cold reads with validated fixtures

[#247](https://github.com/ignaciosp82/VeriTrellis/issues/247) · [Raw samples](history-reads-247-validated.json)

EVD-048 checks every explicitly seeded evidence field before timing. The
previous validator accepted altered selectors and exit codes outside BEN-1.
Older fixtures also used wall-clock manual review times. Use the paired
procedure above with v0.12.0 and 516739b. For this run we copied the three
upgraded databases and restored the generator's manual timestamps with
`strftime('%Y-%m-%dT%H:%M:%fZ',1600000000+id-1,'unixepoch')` before
validation. Fresh seeds already use those timestamps. Validate all three
databases before timing. Compare each parsed response against the
v0.12.0 response on that database and check for twice as many entries as runs.
The separate 15k migration test also checked the schema 12 response.

Pooled whole-command medians in ms on Linux amd64, EPYC 9V74, four CPUs
of quota, 32 GiB memory, overlay storage, SQLite 3.53.1 for validation and
Go 1.27.5 with CGO disabled. Each binary ran 36 cold and 60 warm calls
per scale, alternating first position. Cold means a file eviction request.
The runner does not guarantee an empty device cache.

| Outcomes | Cold v0.12.0 | Cold 516739b | Warm v0.12.0 | Warm 516739b |
|---|---:|---:|---:|---:|
| 15k | 57.05 | 51.69 | 15.76 | 14.00 |
| 1M | 261.28 | 238.00 | 40.83 | 37.96 |
| 20M | 693.60 | 754.10 | 69.16 | 67.30 |

The three 1M cold medians (245.40, 227.26, 210.19) met the 250 ms target.
All pooled warm medians improved. At 20M cold latency increased 8.7%,
with candidate series ranging from 638.34 to 834.62 ms. Investigate
scattered page reads separately before adopting a different layout.
Validation runs outside timing. This change leaves production SQL and
schema 16 unchanged and cannot explain the timing differences.
