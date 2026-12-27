# Grouping benchmark

[Grouped checks](configuration.md#grouping-checks) give each check the same result as standalone profiles and need far fewer processes. These measurements were taken on 2026-12-23 for [#144](https://github.com/ignaciosp82/VeriTrellis/issues/144), before v0.11.0. Times depend on the machine and on how long the tests themselves take, so measure your own project before relying on a ratio.

## Results

Each pair runs the same selection with one standalone profile per check and with reusable groups. *Cold* starts with an empty Go build cache and *warm* with a filled one. Times are medians of the approved run, without the preview. Hosted runners are shared: an earlier round timed the standalone VeriTrellis checks at 87.7 s instead of 120.7 s, so compare the two values of a cell and not one row with another.

| Project | Checks | Config lines | Processes | Cold | Warm |
| --- | --- | --- | --- | --- | --- |
| Fixture, Linux | 401 | 2,415 → 442 | 401 → 15 | 94.6 s → 12.6 s | 84.3 s → 3.1 s |
| Fixture, Windows | 171 | 1,035 → 212 | 171 → 9 | 139.8 s → 21.6 s | 139.6 s → 7.6 s |
| Fixture, macOS | 171 | 1,035 → 212 | 171 → 9 | 171.6 s → 25.9 s | 131.3 s → 6.8 s |
| VeriTrellis Go checks, Linux | 257 | 599 → 39 | 115 → 7 | 162.0 s → 97.1 s | 120.7 s → 50.8 s |

Peak memory of the whole process tree, sampled on Linux only:

| Project | Cold | Warm |
| --- | --- | --- |
| Fixture | 393 → 406 MiB | 141 → 135 MiB |
| VeriTrellis Go checks | 852 → 852 MiB | 330 → 327 MiB |

The tests of the fixture do almost nothing, so its times show the cost of starting `go test`, pytest and the reporter. In VeriTrellis the tests take most of the time and the gain is smaller. Peak memory does not change much. With a cold cache it comes from the Go compiler.

A changed run of 70 checks in one package of the Linux fixture took 0.6 s in two processes, because a group holds at most 64 Go tests. With `--isolated` the full run took 83.4 s, as long as with standalone profiles.

## Equivalence

The benchmark stops with an error unless all of this holds:

- Every check gets its expected result (passed, failed or skipped) with standalone profiles, with groups and with `--isolated`.
- Both layouts select the same criteria, profiles, tests and timeouts. A check with another timeout stays out of the group.
- An approval works only for its own plan and commit.
- `vt diff` between the two layouts finds the earlier evidence of every check and reports no regression or fix.
- A single check never joins a group, and a changed run covers only the changed package.

CI runs these checks on Linux, macOS and Windows for every pull request.

## Planning time

The first round showed that planning the 401 checks took over six seconds, because `vt` read the whole Go executable again for each profile. It now reads each executable once per plan and again before every launch. This reduced the warm grouped run of the Linux fixture from 12.8 s to 3.1 s and the changed run from 11.3 s to 0.6 s. The table shows the times after this fix.

## Reproduce it

You need Git, Python 3.12 or later, the Go version in `go.mod` and pytest. Without pytest the fixture leaves those tests out.

```sh
go build -o vt ./cmd/vt
python scripts/benchmark_grouping.py ./vt --quick --packages 2 --tests 4
python scripts/benchmark_grouping.py ./vt --packages 10 --tests 30 --repeat 3
python scripts/benchmark_grouping.py ./vt --repository 0260020 --repeat 2
```

The first command only checks equivalence, in about half a minute. The second is the Linux fixture and the third compares this repository with its configuration at [0260020](https://github.com/ignaciosp82/VeriTrellis/commit/026002086885835606c0220a47ffe1ca8e12904b), before the [migration](self-verification.md#adding-a-check). Windows and macOS used `--packages 4 --tests 20 --repeat 2`. The report is JSON with the environment, every median and the range of its runs.

The measurements used GitHub-hosted runners with 4 CPUs (`ubuntu-latest`, `windows-latest` and `macos-26-intel`), Go 1.27.5 and Python 3.12. Docker was not measured.

## Runtime baseline for local history

[Issue #213](https://github.com/ignaciosp82/VeriTrellis/issues/213) uses a smaller fixed fixture for repeated measurements. On Linux with Python 3.11+, Go and Git, run from a clean checkout with no competing builds.

```sh
go build -o /tmp/vt ./cmd/vt
python3 -B scripts/benchmark_runtime.py /tmp/vt > /tmp/runtime.json
```

Each of five temporary workspaces contains two Go packages and a JUnit producer. Import compares the first apply with reapplying unchanged definitions. Status compares the first and second status calls after import and selection checks, before verification. Verification compares an empty Go build cache with its reuse on the same revision. The OS page cache is left alone. Setup, approval and report queries are outside the timed interval.

The script checks imported criterion and selector pairs, identical status output within each pair and exact outcomes for every grouped run. Two failures and one skip are deliberate. Commands count distinct check invocations inside one vt call. Linux wait4 reports user plus system CPU time and the highest individual RSS among vt and waited descendants. This differs from the sampled process-tree total above.

Measured at `d6b3fbc` on Linux 6.18.64 amd64, Intel Xeon Platinum 8573C, five CPUs in the affinity mask with a four-CPU quota, Python 3.12.14, Git 2.56.1 and Go 1.27.5. The fixture contained 10,551 bytes before Git initialization, three requirements and 31 checks. All five pairs matched. Values show median (minimum–maximum).

| Scenario | Elapsed ms | CPU ms | Peak RSS MiB | Commands |
| --- | ---: | ---: | ---: | ---: |
| import cold | 55.2 (51.7–59.1) | 48.0 (43.7–65.3) | 16.6 (16.5–16.9) | 0 |
| import warm | 47.1 (46.7–56.9) | 47.6 (44.6–53.8) | 16.6 (16.4–16.8) | 0 |
| status cold | 72.6 (61.4–74.5) | 75.5 (67.0–85.2) | 16.9 (16.7–17.2) | 0 |
| status warm | 69.8 (61.2–86.2) | 74.1 (64.5–87.0) | 16.8 (16.7–17.1) | 0 |
| verify cold | 24315.4 (24234.3–24843.0) | 82811.2 (81804.6–84417.1) | 269.4 (260.3–271.8) | 5 |
| verify warm | 1975.2 (1845.0–2065.6) | 2749.2 (2460.0–2769.1) | 86.7 (86.2–86.9) | 5 |

The cold verification includes Go compilation. Compare like cache states on the same runner. These timings do not isolate SQLite costs or establish a regression threshold. Large history and migration parity belong to #157.
