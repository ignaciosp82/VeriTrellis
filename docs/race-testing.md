# Go race detection

The [CI workflow](../.github/workflows/ci.yml) runs the `race` job on Linux amd64 for pull requests and pushes to main. It uses GCC and CGO independently of the portable build matrix. The race detector only checks paths executed during the run.

## Reproduce

From the repository root on Linux amd64, use Bash, GCC and the Go version in `go.mod`.

```bash
set -o pipefail
export CC=gcc GOFLAGS=-timeout=25m GORACE=atexit_sleep_ms=0
CGO_ENABLED=1 go test -race -count=1 ./... 2>&1 | tee "${TMPDIR:-/tmp}/vt-race.log"
```

The test count disables cached results. The race runtime normally sleeps for one second at exit. Removing that sleep avoids repeated delays when CLI integration tests launch copies of the test executable.

## Diagnose failures

Open **Run Go race detector** in the job log or download the **go-race** artifact within seven days. The pipeline returns the failing test command's status even when `tee` succeeds. The upload step runs after test failures. An early toolchain failure or a cancelled runner may leave no artifact.

Look for `WARNING: DATA RACE` and compare both conflicting accesses and the goroutine creation stacks. Reproduce the affected package and test with the same environment, for example `CGO_ENABLED=1 go test -race -count=10 ./internal/project -run '^TestSQLiteHistoryMigration$'`. Rerun the full suite after the fix.

## Timeout review

The initial budget allows 25 minutes per package and 35 minutes for setup, compilation, tests and log upload together. Before requiring this check in branch protection, review cold and warm runs on GitHub Actions, including the slowest package and integration test timeouts. Investigate stalls separately from race reports. Adjust the budgets if healthy runs lack headroom.
