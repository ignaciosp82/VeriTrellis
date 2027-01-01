"""Check the published CLI index, argument lists, links and safe examples."""
from contextlib import closing
import json
import sqlite3
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import tomllib

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"
CLI = DOCS / "cli"


def read(path):
    return path.read_text(encoding="utf-8")


def check_links(path):
    for target in re.findall(r"\]\(([^)]+)\)", read(path)):
        if target.startswith(("https://", "http://")):
            continue
        name, _, anchor = target.partition("#")
        dest = path.parent / name if name else path
        if not dest.exists():
            raise ValueError(f"{path}: missing {target}")
        if anchor:
            headings = re.findall(r"^#+ (.+)$", read(dest), re.MULTILINE)
            if anchor not in [h.lower().replace(" ", "-") for h in headings]:
                raise ValueError(f"{path}: missing heading {target}")


def check_reference(binary):
    help_text = subprocess.check_output([binary, "--help"], text=True)
    commands = {}
    for usage in help_text.removeprefix("Usage: ").split(" | vt "):
        name = re.match(r"[a-z-]+(?: [a-z][a-z-]*)*", usage.removeprefix("vt ")).group()
        commands.setdefault(name, set()).update(re.findall(r"--[a-z-]+", usage))

    for index in (ROOT / "README.md", CLI / "README.md"):
        rows = re.findall(r"^\| \[`vt ([a-z -]+)`\]\(([^)]+)\)", read(index), re.MULTILINE)
        if sorted(name for name, _ in rows) != sorted(commands):
            raise ValueError(f"{index}: expected {sorted(commands)}, found {rows}")
        for name, link in rows:
            page = read(index.parent / link)
            options = set(re.findall(r"^\| `(--[a-z-]+)`", page, re.MULTILINE))
            syntax = page.split("## Usage")[1].split("## Arguments")[0]
            if not page.startswith("# vt " + name + "\n") or options != commands[name] or set(re.findall(r"--[a-z-]+", syntax)) != options:
                raise ValueError(f"{name}: expected {commands[name]}, found {options}")

    for name, flags in commands.items():
        if name in ("init", "scan", "requirements import"):
            continue
        proc = subprocess.run([binary, *name.split(), "--help"], capture_output=True, text=True)
        actual = {"--" + flag for flag in re.findall(r"^  -([a-z-]+)\b", proc.stdout + proc.stderr, re.MULTILINE)}
        if actual != flags:
            raise ValueError(f"{name}: parser flags {actual} differ from help {flags}")

    check_skill(commands)
    check_stability(commands, binary)
    check_links(ROOT / "README.md")
    for page in (ROOT / "examples").glob("*/README.md"):
        check_links(page)
    for page in CLI.glob("*.md"):
        check_links(page)
    for guide in ("configuration", "test-mappings", "quality-gates", "troubleshooting", "stability"):
        check_links(DOCS / (guide + ".md"))


def check_skill(commands):
    """Keep the agent skill in step with the CLI: every command is covered and
    every vt invocation it shows uses a real command and its real flags."""
    skill = ROOT / "internal/project/agent_skill"
    pages = sorted(skill.rglob("*.md"))
    text = "\n".join(read(page) for page in pages)
    for name in commands:
        if not re.search(r"\bvt " + re.escape(name) + r"(?![a-z-])", text):
            raise ValueError(f"agent skill does not mention vt {name}")
    snippets = re.findall(r"`(vt [^`\n]+)`", text)
    for block in re.findall(r"```[a-z]*\n(.*?)```", text, re.DOTALL):
        snippets += [line.strip() for line in block.splitlines() if line.strip().startswith("vt ")]
    for snippet in snippets:
        words = snippet.split()[1:]
        names = [name for name in commands if words[: len(name.split())] == name.split()]
        if not names:
            raise ValueError(f"agent skill uses an unknown command: {snippet}")
        name = max(names, key=len)
        unknown = set(re.findall(r"(?<![a-z-])--[a-z-]+", snippet)) - commands[name]
        if unknown:
            raise ValueError(f"agent skill uses unknown flags {sorted(unknown)} in: {snippet}")
    for page in pages:
        check_links(page)


def check_stability(commands, binary):
    """Keep the stability inventory in step with the surfaces it promises."""
    page = read(DOCS / "stability.md")
    inventory = page.split("## Current inventory")[1]

    def listed(label):
        line = re.search(r"^- " + label + r": (.+)$", inventory, re.MULTILINE)
        if not line:
            raise ValueError(f"stability inventory lacks {label}")
        return line.group(1)

    documented = set(re.findall(r"`vt ([a-z -]+)`", listed("Commands")))
    if documented != set(commands):
        raise ValueError(f"stability commands: expected {sorted(commands)}, found {sorted(documented)}")
    for label, source, pattern in (
        ("MCP tools", "server.go", r'addQuery\(server, unavailable, "([a-z_]+)"'),
        ("Opt-in MCP tools", "requests.go", r'addRequest\(server, "([a-z_]+)"'),
    ):
        tools = set(re.findall(pattern, read(ROOT / "internal/localmcp" / source)))
        if not tools or set(re.findall(r"`([a-z_]+)`", listed(label))) != tools:
            raise ValueError(f"stability {label}: expected {sorted(tools)}")
    # Verify the schema actually created by the CLI regardless of build tags
    # or the source file that declares the storage version.
    with tempfile.TemporaryDirectory() as tmp:
        subprocess.run([binary, "init"], cwd=tmp, check=True, stdout=subprocess.DEVNULL)
        uri = (Path(tmp) / ".veritrellis/state.db").as_uri() + "?mode=ro"
        with closing(sqlite3.connect(uri, uri=True)) as db:
            schema = str(db.execute("PRAGMA user_version").fetchone()[0])
    if listed("Database schema version") != schema + ".":
        raise ValueError(f"stability database schema: expected {schema}")
    bundle = re.search(r'BundleSchema\s+= "([^"]+)"', read(ROOT / "internal/project/evidence_bundle.go")).group(1)
    if listed("Evidence bundle schema") != f"`{bundle}`.":
        raise ValueError(f"stability bundle schema: expected {bundle}")
    targets = re.search(r"TARGETS = \((.*?)\)", read(ROOT / "scripts/release.py"), re.DOTALL).group(1)
    if re.findall(r"`([a-z0-9/]+)`", listed("Release targets")) != re.findall(r'"([a-z0-9/]+)"', targets):
        raise ValueError("stability release targets differ from scripts/release.py")


def check_examples(binary, root):
    root.mkdir()
    shutil.copytree(ROOT / "examples/downstream-js/openspec", root / "openspec")
    for name in ("init", "scan", "requirements-import", "requirement", "status", "history",
                 "history-stats", "history-status", "history-doctor", "report", "integrate"):
        page = read(CLI / (name + ".md"))
        examples = page.split("```sh\n")[1].split("```")[0].splitlines()
        excerpt = page.split("```text\n")[-1].split("```")[0].strip()
        expected = excerpt if name.startswith("history-") else excerpt.splitlines()[0]
        output = []
        for example in examples:
            if ">" in example:
                continue
            command, *args = example.split()
            if command != "vt" or args[0] not in ("init", "scan", "requirements", "requirement", "status", "history", "report", "integrate"):
                raise ValueError(f"unexpected example {example}")
            output.append(subprocess.check_output([binary, *args], cwd=root, text=True))
        if expected not in "".join(output):
            raise ValueError(f"{name}: expected {expected!r}, received {output}")


def check_example_selectors(binary, root):
    """Use vt's YAML importer. Example projects have separate mapping scopes."""
    def selectors(directory):
        def run(*args):
            return subprocess.check_output([binary, *args], cwd=directory, text=True)
        run("init")
        run("requirements", "import", "--apply")
        status = json.loads(run("status", "--format", "json"))
        return {check["selector"] for requirement in status["requirements"]
                for criterion in requirement["criteria"] for check in criterion["checks"]}

    shutil.copytree(ROOT / "openspec/specs", root / "openspec/specs")
    (root / "verification").mkdir()
    shutil.copy(ROOT / "verification/test-mappings.yaml", root / "verification")
    config = root / "veritrellis.toml"
    shutil.copy(ROOT / "verification/verification.toml", config)
    mapped = selectors(root)
    profiles = tomllib.loads(read(config))["profiles"].values()
    for selector in mapped:
        if selector.startswith("examples/") and not any(p["selector"] == selector for p in profiles):
            raise ValueError(f"{selector} missing from verification/verification.toml")
    for profile in profiles:
        selector = profile["selector"]
        paths = [arg for arg in [selector, *profile["command"]] if arg.startswith("examples/")]
        if paths and selector not in mapped:
            raise ValueError(f"{selector} missing from verification/test-mappings.yaml")
        for path in paths:
            if not (ROOT / path.partition("::")[0]).exists():
                raise ValueError(f"missing example path {path}")

    for source in (ROOT / "examples").glob("*/veritrellis.toml"):
        specs = source.parent / "openspec/specs"
        if source.parent.name == "dependency-scan":
            continue  # The dependency scan pilot imports repository specs separately.
        project = root.parent / source.parent.name
        shutil.copytree(specs, project / "openspec/specs")
        shutil.copy(source, project)
        shutil.copy(source.parent / "test-mappings.yaml", project)
        expected = {p["selector"] for p in tomllib.loads(read(source))["profiles"].values()}
        actual = selectors(project)
        if actual != expected:
            raise ValueError(f"{source}: expected selectors {sorted(expected)}, found {sorted(actual)}")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as temp:
        binary = Path(temp) / ("vt.exe" if os.name == "nt" else "vt")
        subprocess.run(["go", "build", "-mod=readonly", "-o", binary, "./cmd/vt"], cwd=ROOT, check=True)
        check_reference(binary)
        check_examples(binary, Path(temp) / "discount")
        check_example_selectors(binary, Path(temp) / "repository")
        print("CLI reference and examples verified.")
