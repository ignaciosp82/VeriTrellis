# Cross-package coverage in pull requests

The [coverage workflow](../.github/workflows/coverage.yml) measures the exact base and head commits in separate Linux jobs. Both use the same test flags, disable CGO and use the Go version from their checkout's `go.mod`. Running all packages with `-coverpkg=./...` includes library code reached through CLI tests.

Each successful job publishes its profile (`coverage.out`), function report, revision and configuration for seven days in **coverage-base** or **coverage-head**. The comparison job reads these artifacts as data and publishes the summary in GitHub Actions. Fork PRs use the ordinary `pull_request` event with read-only repository access. Checkout credentials are discarded. No secrets, write token, external coverage service or PR comments are needed.

## Interpret the summary

Use the profile counts for both sides. The diagnostic `go tool cover -func` total can differ because Go 1.27.5 sums blocks inside declared functions. The profile also includes function literals in package-level initializers. At `e5d4e60` the local profile contained 8,117 covered statements out of 9,355 (86.77%). Excluding 17 covered initializer statements gives 8,100 out of 9,338 (86.74%, printed as 86.7%). This example is not a threshold.

The [repository helper](../scripts/compare_coverage.py) counts statements in Go set-mode profiles. When multiple binaries report the same source block, any hit covers it and its statements count once. Check both the covered and measured counts. For example, moving from 3/4 to 3/8 lowers coverage by 37.5 percentage points even though the number of covered statements stays constant. File counts identify additions and removals. Net changes cannot establish which individual lines lost coverage.

Reports use PR-controlled code and are advisory only. Check revision.txt in each artifact before comparing results. Failed Go tests still fail the measurement job and the workflow. The comparison job can run after a failure, but partial profiles from failed tests are never uploaded. Missing, malformed or empty profiles and differences in Go version, OS, architecture or CGO settings make the comparison unavailable. Missing evidence does not count as zero or as a pass. Requirements, evidence and vt gates remain unchanged.

Before proposing a blocking threshold, repeat runs on unchanged commits to quantify variance and inspect changes in measured scope. Specify the acceptable decrease in percentage points, the handling of unavailable inputs and the exceptions for scope changes in a separate reviewed proposal.

## Reproduce

From each checkout run the following with a different absolute output directory outside the repository. Set `side=base` for the first checkout and `side=head` for the second.

```bash
set -e
export CGO_ENABLED=0 GOTOOLCHAIN=local
out="$HOME/vt-profiles/coverage-$side"
mkdir -p "$out"
git rev-parse HEAD > "$out/revision.txt"
go env GOVERSION GOOS GOARCH CGO_ENABLED > "$out/config.txt"
go test -count=1 -coverpkg=./... -coverprofile="$out/coverage.out" ./...
go tool cover -func="$out/coverage.out" > "$out/functions.txt"
```

Use a fresh output directory for each comparison. After both runs succeed, run these commands from the head checkout.

```bash
python3 -B scripts/test_compare_coverage.py
python3 -I scripts/compare_coverage.py "$HOME/vt-profiles"
```
