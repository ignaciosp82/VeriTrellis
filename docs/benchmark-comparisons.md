# Advisory benchmark comparisons

Run **Actions → Advisory benchmarks → Run workflow** on a trusted branch. Select 15k for routine comparisons. The 1M and 20M choices regenerate the migration fixture six times. Allow hours and at least 12 GiB free for 20M. Download the `benchmarks-<commit>` artifact and inspect `report.json`. A timing warning leaves the job green. A failed functional check stops publication.

## Reading the report

- Both builds run sequentially on one Linux runner using the same Go toolchain. The workflow pins v0.12.0 as the performance baseline and revision 258382a as the schema 12 seeder. The report records revision IDs, binary hashes, runtime versions, fixture settings and raw samples.
- The [grouping fixture](../scripts/benchmark_grouping.py) compares independent commands and groups under cold and warm Go caches. It uses two packages, four cases per suite and the standard oversized package to exercise splitting. Each timed run checks outcomes and command counts after the timer stops. Intentional failures and skips must match exactly.
- The [migration fixture](history-benchmark.md) validates all generated outcomes and reviews. Compare schema 16 cold and warm reads and upgrade duration in milliseconds. Each warm sample is the median of five calls. Cold cache eviction is advisory. These timings do not cover full snapshot validation. Peak memory and file size remain available as raw observations.
- For each metric compare three samples per build. Flag a regression if the candidate median exceeds the baseline median by more than both 10% of baseline and the wider observed range. Stable includes improvements. Missing, nonpositive or nonfinite samples and incompatible environments are inconclusive. A regression takes precedence over an inconclusive metric. Inspect individual metrics and repeat noisy results before drawing conclusions.

## Local reproduction

Use Linux, Python 3.12 with pytest in an activated virtual environment, Git and the Go version in go.mod. Run from a clean checkout. Use trusted revisions only. The scripts execute both builds and their test commands.

```bash
set -eu
export SEED=258382a151c22f78caea906f799ff8288dc2adb7
export BASE=55f59c42bcdb1d8c3da1d8778e2d7efcce14cf43
export GITHUB_SHA=$(git rev-parse HEAD)
export CGO_ENABLED=0
work=$(mktemp -d)
for ref in "$SEED" "$BASE" "$GITHUB_SHA"; do
  dir=$(mktemp -d)
  git archive "$ref" | tar -x -C "$dir"
  (cd "$dir" && go build -trimpath -buildvcs=false -o "$work/$ref" ./cmd/vt)
done
python -B scripts/test_compare_benchmarks.py
python -B scripts/compare_benchmarks.py "$work/$SEED" "$work/$BASE" "$work/$GITHUB_SHA" "$work/report.json" --scale 15k
```

Choose a fresh output path for each run. Retain the report for comparisons and discard temporary builds after use.
