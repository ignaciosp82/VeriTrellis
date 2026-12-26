"""Collect sanitized provider receipts or check them offline against release scenarios."""
from hashlib import sha256
import json
from pathlib import Path
import re
import sys


ROOT = Path(__file__).resolve().parents[1]
RECEIPTS = ROOT / "verification/pilot-receipts.json"
SCENARIOS = {
    "CI-005-01": ("0.11.0", "pull_request"),
    "CI-006-01": ("0.11.0", "merge_request_event"),
    "DST-002-01": ("0.11.0", "push"),
    "DST-003-01": ("0.11.0-rc.2", "pull_request"),
}


def read(path):
    return json.loads(path.read_text(encoding="utf-8"))


def require(condition, message):
    if not condition:
        raise ValueError(message)


def fingerprint(event):
    paths = ["discount.mjs", "discount.test.mjs", "release.toml", "test-mappings.yaml", "veritrellis.toml",
             "ci_verify.py", ".gitlab-ci.yml" if event == "merge_request_event" else ".github/workflows/verify.yml"]
    source = ROOT / "examples/downstream-js"
    content = {p: (source / p).read_text(encoding="utf-8") for p in paths}
    return sha256(json.dumps(content, sort_keys=True).encode()).hexdigest()


def collect(directory, metadata, trace, archive, run=None):
    data = read(metadata)
    require(data["digest"] == "sha256:" + sha256(archive.read_bytes()).hexdigest(), "artifact digest")
    log = trace.read_text(encoding="utf-8")
    if run:
        data["run"] = int(run)
        data["package"] = re.search(r"SHA-256 verified for (vt_\S+)", log)[1]
        if data["event"] == "pull_request":
            url = f"https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/{run}/artifacts/{data['artifact']}"
            require(url in log, "missing summary link")
            data["url"] = url
    else:
        data["package"] = re.search(r"(vt_\S+): OK", log)[1]
    report = read(directory / "vt-report.json")
    html = (directory / "vt-report.html").read_text(encoding="utf-8")
    require(html and report["revision"], "missing reports")
    item, = report["requirements"]
    criterion, = item["criteria"]
    require((item["id"], criterion["id"]) == ("DIS-001", "DIS-001-01"), "unexpected scenario")
    data["history"] = [{k: e[k] for k in ("revision", "id", "result", "current", "exit_code")}
                       for e in criterion["evidence_history"]]
    data["head"] = report["revision"]
    data["gate"] = read(directory / "vt-gate.json")["result"]
    data["gate_badge"] = read(directory / "vt-badges" / "gate.json")["message"]
    if data["event"] != "push":
        evolution = report["evolution"]
        data["base"] = evolution["base"]
        change, = evolution["requirements"][0]["changes"]
        data["transition"] = change["state"]
        data["summary"] = next(line[line.index("| DIS-001 |"):].strip()
                               for line in log.splitlines() if "| DIS-001 |" in line)
        if not run:
            require(data["summary"] in (directory / "vt-summary.md").read_text(encoding="utf-8"), "summary")
        for side in ("base", "head"):
            evidence = change[side + "_evidence"]
            require(evidence["fragment"] in html, "missing HTML evidence")
            require(any(e["revision"] == data[side] and e["id"] == evidence["id"]
                        and e["result"] == evidence["result"] for e in data["history"]), "linked evidence")
    for side, name in (("base", "vt-base-plan.json"), ("head", "vt-plan.json")):
        if side in data:
            plan = read(directory / name)
            check, = plan["checks"]
            require(plan["approval"] and not plan["blocked"] and plan["revision"] == data[side]
                    and check["criterion"] == "DIS-001-01" and check["selector"] == "negative-discount", name)
            data[side + "_approval"] = plan["approval"]
    return data


def validate(scenario, receipt):
    version, event = SCENARIOS[scenario]
    require(receipt["template"] == fingerprint(event), "Pilot inputs changed. Review and refresh receipts.")
    observed = []
    for job in receipt["jobs"]:
        require(job["event"] == event and job["job"] and job["time"], "provider job")
        require(re.fullmatch(r"sha256:[0-9a-f]{64}", job["digest"]), "artifact digest")
        package = re.fullmatch(r"vt_" + re.escape(version) + r"_(linux|windows|darwin)_(amd64|arm64)\.(tar\.gz|zip)",
                               job["package"])
        require(package, "wrong release")
        if event != "merge_request_event":
            require(job["run"] and job["artifact"] and job["attempt"] >= 1, "GitHub provenance")
        current, = [e for e in job["history"] if e["current"]]
        passed = current["result"] == "PASSED"
        require(current["result"] in ("PASSED", "FAILED") and current["exit_code"] == int(not passed),
                "check outcome")
        require(job["result"] == ("success" if passed else "failed" if event == "merge_request_event"
                                  else "failure"), "job outcome")
        require(current["revision"] == job["head"] and re.fullmatch("[0-9a-f]{64}", job["head_approval"]),
                "head plan")
        require(job["gate"] == ("PASSED" if passed else "FAILED") and job["gate_badge"] == job["gate"].lower(),
                "job, gate decision and gate badge disagree")
        observed.append((package[1], passed))
        if event == "push":
            continue
        if event == "pull_request":
            require(job["url"] == "https://github.com/ignaciosp82/VeriTrellis-js-pilot/actions/runs/"
                    f"{job['run']}/artifacts/{job['artifact']}", "artifact link")
        previous, = [e for e in job["history"] if not e["current"]]
        state = "FIXED" if passed else "REGRESSION"
        require(job["transition"] == state and previous["result"] == ("FAILED" if passed else "PASSED")
                and previous["revision"] == job["base"] != job["head"]
                and re.fullmatch("[0-9a-f]{64}", job["base_approval"]), "base plan or transition")
        require("| DIS-001 | DIS-001-01 |" in job["summary"] and
                f"| {state} | {previous['result']} #{previous['id']} | {current['result']} #{current['id']} |"
                in job["summary"], "trace and evidence disagree")
    expected = [("linux", False), ("linux", True)]
    if event == "push":
        expected.extend([("darwin", True), ("windows", True)])
    require(sorted(observed) == sorted(expected), "missing or duplicate pilot outcome")


def capture(folder):
    jobs = []
    for directory in sorted(folder.iterdir()):
        if directory.name.startswith("gl"):
            jobs.append(collect(directory / "vt-artifacts", directory / "metadata.json",
                                directory / "summary.log", directory / "artifact.zip"))
        else:
            for trace in sorted(directory.glob("*.log")):
                jobs.append(collect(trace.with_suffix(""), trace.with_suffix(".json"), trace,
                                    trace.with_suffix(".zip"), directory.name))
    receipts = {}
    for scenario, (version, event) in SCENARIOS.items():
        receipts[scenario] = {"template": fingerprint(event), "jobs": [
            job for job in jobs if job["event"] == event and job["package"].startswith(f"vt_{version}_")]}
        validate(scenario, receipts[scenario])
    RECEIPTS.write_text(json.dumps(receipts, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    if sys.argv[1] == "capture":
        capture(Path(sys.argv[2]))
    else:
        validate(sys.argv[1], read(RECEIPTS)[sys.argv[1]])
