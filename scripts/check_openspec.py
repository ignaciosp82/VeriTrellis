"""Compare the upstream OpenSpec parser and vt on the same small project."""

import argparse
import json
from pathlib import Path
import subprocess
import tempfile


SPEC = """# Saved views

## Purpose

Keep saved views available after restarting the application.

## Requirements

### Requirement: VIEW-001 Save a view

The application SHALL persist the selected filters.

#### Scenario: VIEW-001-01 Restart

- **WHEN** a user restarts the application
- **THEN** the saved filters remain available

~~~markdown
### Requirement: FAKE-001 Markdown example
#### Scenario: FAKE-001-01 Example only
~~~

#### Scenario: VIEW-001-02 Edit ####

- **WHEN** a user changes the filters
- **THEN** the saved view reflects the edit

### Requirement: VIEW-002 Delete a view

The application SHALL support deleting a saved view.

#### Scenario: VIEW-002-01 Delete

- **WHEN** a user deletes a view
- **THEN** the view disappears
"""

EXPECTED = [
    ("VIEW-001", ["VIEW-001-01", "VIEW-001-02"]),
    ("VIEW-002", ["VIEW-002-01"]),
]


def check(label, actual):
    if actual != EXPECTED:
        raise SystemExit(f"{label} IDs differ. Expected {EXPECTED!r}, got {actual!r}")
    print(f"{label} IDs match {actual!r}", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("vt", type=Path)
    parser.add_argument("openspec", type=Path)
    parser.add_argument("version")
    args = parser.parse_args()
    vt = str(args.vt.absolute())
    cli = str(args.openspec.absolute())

    with tempfile.TemporaryDirectory(prefix="vt-openspec-") as directory:
        def run(*command):
            return subprocess.check_output(command, cwd=directory, text=True)

        version = run(cli, "--version").strip()
        print(f"OpenSpec CLI {version} (expected {args.version})", flush=True)
        if version != args.version:
            raise SystemExit("Install the exact OpenSpec CLI version pinned in CI.")

        spec = Path(directory, "openspec/specs/views/spec.md")
        spec.parent.mkdir(parents=True)
        spec.write_text(SPEC, encoding="utf-8")
        run(cli, "validate", "views", "--type", "spec", "--strict", "--no-interactive")
        upstream = json.loads(run(cli, "show", "views", "--type", "spec", "--json"))
        check("OpenSpec", [
            (item["name"].split()[0], [s["name"].split()[0] for s in item["scenarios"]])
            for item in upstream["requirements"]
        ])

        run("git", "init", "--quiet")
        run(vt, "init")
        run("git", "add", "openspec", "veritrellis.toml")
        run("git", "-c", "user.name=Compatibility", "-c", "user.email=ci@example.invalid",
            "-c", "commit.gpgsign=false", "commit", "-qm", "Import fixture")
        run(vt, "requirements", "import", "--apply")
        status = json.loads(run(vt, "status", "--format", "json"))
        check("vt", [
            (item["id"], [c["id"] for c in item["criteria"]])
            for item in status["requirements"]
        ])


if __name__ == "__main__":
    main()
