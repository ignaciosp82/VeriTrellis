"""Build and check VeriTrellis release archives using the Python standard library."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import queue
import re
import subprocess
import tarfile
import tempfile
import threading
import zipfile


TARGETS = (
    "windows/amd64", "windows/arm64",
    "darwin/amd64", "darwin/arm64",
    "linux/amd64", "linux/arm64",
)
MANIFEST = "SHA256SUMS.txt"


def version_number(value):
    if not re.fullmatch(r"v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)(?:-rc\.[1-9][0-9]*)?", value):
        raise argparse.ArgumentTypeError("expected a version tag such as v0.1.0 or v0.2.0-rc.1")
    return value


def commit_hash(value):
    if not re.fullmatch(r"[a-f0-9]{40}", value):
        raise argparse.ArgumentTypeError("expected a 40-character Git commit SHA")
    return value


def go_target():
    return subprocess.check_output(["go", "env", "GOHOSTOS", "GOHOSTARCH"], text=True).split()


def package_name(version, target):
    os_name, architecture = target.split("/")
    extension = "zip" if os_name == "windows" else "tar.gz"
    return f"vt_{version[1:]}_{os_name}_{architecture}.{extension}"


def package_binary(version, commit, output, target):
    output.mkdir(parents=True, exist_ok=True)
    os_name, architecture = target.split("/")
    name = "vt.exe" if os_name == "windows" else "vt"
    with tempfile.TemporaryDirectory() as temporary:
        binary = Path(temporary) / name
        subprocess.run(
            ["go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false",
             "-ldflags", f"-X main.releaseVersion={version} -X main.releaseCommit={commit}",
             "-o", str(binary), "./cmd/vt"],
            env=dict(os.environ, CGO_ENABLED="0", GOOS=os_name, GOARCH=architecture),
            check=True,
        )
        archive = output / package_name(version, target)
        if os_name == "windows":
            with zipfile.ZipFile(archive, "x", compression=zipfile.ZIP_DEFLATED) as bundle:
                bundle.write(binary, name)
        else:
            with tarfile.open(archive, "x:gz") as bundle:
                info = tarfile.TarInfo(name)
                info.mode = 0o755
                info.size = binary.stat().st_size
                with binary.open("rb") as source:
                    bundle.addfile(info, source)
        return archive


def manifest_bytes(directory, names):
    lines = []
    for name in sorted(names):
        with (directory / name).open("rb") as source:
            checksum = hashlib.file_digest(source, "sha256").hexdigest()
        lines.append(f"{checksum}  {name}\n")
    return "".join(lines).encode("ascii")


def check_manifest(directory, names):
    if (directory / MANIFEST).read_bytes() != manifest_bytes(directory, names):
        raise ValueError("archive SHA-256 checksums do not match the manifest")


def extract_binary(archive, directory):
    if archive.suffix == ".zip":
        binary = directory / "vt.exe"
        with zipfile.ZipFile(archive) as bundle:
            if bundle.namelist() != [binary.name]:
                raise ValueError("unexpected ZIP members")
            binary.write_bytes(bundle.read(binary.name))
    else:
        binary = directory / "vt"
        with tarfile.open(archive, "r:gz") as bundle:
            members = bundle.getmembers()
            if len(members) != 1 or members[0].name != binary.name or not members[0].isfile():
                raise ValueError("unexpected tar members")
            if members[0].mode & 0o111 != 0o111:
                raise ValueError("packaged vt is missing executable permissions")
            with bundle.extractfile(members[0]) as source:
                binary.write_bytes(source.read())
        binary.chmod(0o755)
    return binary


def probe_mcp(binary, root):
    with subprocess.Popen(
        [str(binary), "mcp", "serve", "--project", str(root)],
        stdin=subprocess.PIPE, stdout=subprocess.PIPE,
        text=True, encoding="utf-8",
    ) as process:
        responses = queue.Queue()

        def read_responses():
            for line in process.stdout:
                responses.put(line)
            responses.put(None)

        reader = threading.Thread(target=read_responses, daemon=True)
        reader.start()

        def send(message):
            process.stdin.write(json.dumps({"jsonrpc": "2.0", **message}) + "\n")
            process.stdin.flush()

        def request(identifier, method, params):
            send({"id": identifier, "method": method, "params": params})
            response = json.loads(responses.get(timeout=15) or "{}")
            if response.get("id") != identifier or "result" not in response:
                raise ValueError(f"unexpected MCP response to {method}: {response}")
            return response["result"]

        try:
            request(1, "initialize", {
                "protocolVersion": "2025-11-25",
                "capabilities": {},
                "clientInfo": {"name": "vt-release-check", "version": "1"},
            })
            send({"method": "notifications/initialized"})
            result = request(2, "tools/call", {
                "name": "get_requirement_details", "arguments": {"id": "REQ-001"},
            })
            if result.get("isError") or result.get("structuredContent", {}).get("id") != "REQ-001":
                raise ValueError(f"unexpected MCP requirement details: {result}")
        finally:
            process.stdin.close()
            try:
                process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()
            reader.join()
        if process.returncode:
            raise ValueError(f"MCP server exited with status {process.returncode}")


def smoke_test(archive, version, commit):
    with tempfile.TemporaryDirectory() as temporary:
        root = Path(temporary)
        binary = extract_binary(archive, root)
        spec = root / "openspec" / "specs" / "example" / "spec.md"
        spec.parent.mkdir(parents=True)
        spec.write_text(
            "## Requirements\n\n### Requirement: REQ-001 Example\n\n"
            "#### Scenario: SC-001 Inspect the sample project\n",
            encoding="utf-8",
        )

        def vt(*args):
            return subprocess.check_output([str(binary), *args], cwd=root, text=True, timeout=30)

        if vt("--version").strip() != f"vt {version} ({commit})":
            raise ValueError("packaged version or commit is incorrect")
        vt("init")
        if "REQ-001" not in vt("scan"):
            raise ValueError("packaged CLI did not discover the sample requirement")
        vt("requirements", "import", "--apply")
        status = json.loads(vt("status", "--format", "json"))
        if [item["id"] for item in status["requirements"]] != ["REQ-001"]:
            raise ValueError("packaged CLI did not report the imported requirement")
        probe_mcp(binary, root)


def self_test():
    version, commit = "v0.0.0", "0" * 40
    with tempfile.TemporaryDirectory() as temporary:
        output = Path(temporary)
        archive = package_binary(version, commit, output, "/".join(go_target()))
        smoke_test(archive, version, commit)
        names = [archive.name]
        (output / MANIFEST).write_bytes(manifest_bytes(output, names))
        check_manifest(output, names)
        with archive.open("ab") as modified:
            modified.write(b"changed")
        try:
            check_manifest(output, names)
        except ValueError:
            pass
        else:
            raise AssertionError("manifest accepted altered bytes")
        archive.unlink()
        try:
            check_manifest(output, names)
        except FileNotFoundError:
            pass
        else:
            raise AssertionError("manifest accepted a missing archive")
    print("Release package, CLI, MCP, and checksum checks passed.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    for name in ("package", "smoke", "manifest", "verify"):
        command = commands.add_parser(name)
        command.add_argument("version", type=version_number)
        command.add_argument("directory", type=Path)
        if name in ("package", "smoke"):
            command.add_argument("commit", type=commit_hash)
            command.add_argument("--target", choices=TARGETS)
    commands.add_parser("self-test")
    args = parser.parse_args()
    if args.command == "self-test":
        self_test()
        return
    if args.command in ("package", "smoke"):
        host = "/".join(go_target())
        target = args.target or host
        if args.command == "package":
            print(package_binary(args.version, args.commit, args.directory, target))
        else:
            if target != host:
                parser.error(f"smoke test needs a {target} host (current host is {host})")
            smoke_test(args.directory / package_name(args.version, target), args.version, args.commit)
        return

    names = {package_name(args.version, target) for target in TARGETS}
    archives = {path.name for path in args.directory.iterdir() if path.name.endswith((".zip", ".tar.gz"))}
    if archives != names:
        parser.error(f"release archive set differs: missing {sorted(names - archives)}, unexpected {sorted(archives - names)}")
    if args.command == "manifest":
        (args.directory / MANIFEST).write_bytes(manifest_bytes(args.directory, names))
    else:
        check_manifest(args.directory, names)


if __name__ == "__main__":
    main()
