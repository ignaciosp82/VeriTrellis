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
