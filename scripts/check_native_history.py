"""Run native short-key integration tests in explicitly tagged test binaries."""
import json
import os
import subprocess

TESTS = (
    "TestNativeRejectProduction", "TestNativeShortKey", "TestHistoryStorageWorkload", "TestEvidenceBatchAttribution",
    "TestCompactSharedResult", "TestHistoryTemplateEncoding", "TestHistoryOversizedTemplate",
    "TestHistoryAtomicVerification", "TestEvidencePortability", "TestGoGroupMixedEvidence",
    "TestVerificationHistory", "TestVerificationTrend", "TestGateCommand", "TestHistoryShortBatchRollback",
)

if __name__ == "__main__":
    run = subprocess.run(["go", "test", "-json", "-count=1", "-tags=vt_history17",
                          "-run", "^(" + "|".join(TESTS) + ")$", "./cmd/vt", "./internal/project"],
                         stdout=subprocess.PIPE, text=True, env=dict(os.environ, CGO_ENABLED="0"))
    passed = set()
    for line in run.stdout.splitlines():
        event = json.loads(line)
        if event["Action"] == "pass" and "Test" in event:
            passed.add(event["Test"])
        if run.returncode and "Output" in event:
            print(event["Output"], end="")
    run.check_returncode()
    missing = set(TESTS) - passed
    if missing:
        raise SystemExit(f"missing or skipped native checks: {sorted(missing)}")
    print(f"Passed {len(TESTS)} native history tests")
