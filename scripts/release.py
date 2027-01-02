"""Build and check VeriTrellis release archives using the Python standard library."""

import argparse
import gzip
import hashlib
import io
import json
import os
from pathlib import Path
import queue
import re
import sqlite3
import subprocess
from contextlib import closing
import tarfile
import sys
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


def project_license(path):
    data = path.read_bytes()
    if not data.decode("utf-8-sig").strip():
        raise ValueError("empty project license")
    return data


def release_documents(target):
    """Collect attribution from the same package graph and target as the build."""
    os_name, architecture = target.split("/")
    env = dict(os.environ, CGO_ENABLED="0", GOOS=os_name, GOARCH=architecture)
    license_data = project_license(Path("LICENSE"))
    go = json.loads(subprocess.check_output(["go", "env", "-json", "GOROOT", "GOVERSION"], env=env))
    template = "{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}\t{{.Dir}}{{end}}{{end}}"
    modules = subprocess.check_output(
        ["go", "list", "-buildvcs=false", "-tags=", "-mod=readonly", "-deps", "-f", template, "./cmd/vt"], env=env, encoding="utf-8"
    )
    components = {go["GOVERSION"]: Path(go["GOROOT"])}
    for line in modules.splitlines():
        if line:
            label, directory = line.split("\t", 1)
            if not directory:
                raise ValueError(f"missing module directory for {label}")
            components[label] = Path(directory)

    notices = ["VeriTrellis third-party notices\n"]
    for label, directory in sorted(components.items()):
        files = sorted(path for path in directory.iterdir() if path.is_file()
                       and path.name.upper().startswith(("LICENSE", "LICENCE", "COPYING", "NOTICE", "PATENTS")))
        if not any(path.name.upper().startswith(("LICENSE", "LICENCE", "COPYING")) for path in files):
            raise ValueError(f"missing license for {label}")
        for path in files:
            text = path.read_text(encoding="utf-8")
            if not text.strip():
                raise ValueError(f"empty {path.name} for {label}")
            notices.append(f"\n--- {label} / {path.name} ---\n\n{text}\n")
    return {"LICENSE": license_data,
            "THIRD_PARTY_NOTICES.txt": "".join(notices).encode("utf-8")}


def package_binary(version, commit, output, target):
    output.mkdir(parents=True, exist_ok=True)
    os_name, architecture = target.split("/")
    name = "vt.exe" if os_name == "windows" else "vt"
    with tempfile.TemporaryDirectory() as temporary:
        binary = Path(temporary) / name
        subprocess.run(
            ["go", "build", "-tags=", "-mod=readonly", "-trimpath", "-buildvcs=false",
             "-ldflags", f"-X main.releaseVersion={version} -X main.releaseCommit={commit}",
             "-o", str(binary), "./cmd/vt"],
            env=dict(os.environ, CGO_ENABLED="0", GOOS=os_name, GOARCH=architecture),
            check=True,
        )
        documents = release_documents(target)
        archive = output / package_name(version, target)
        if os_name == "windows":
            with zipfile.ZipFile(archive, "x", compression=zipfile.ZIP_DEFLATED) as bundle:
                # Fixed entry metadata makes a retry of the same build reproducible.
                bundle.writestr(zipfile.ZipInfo(name), binary.read_bytes(), zipfile.ZIP_DEFLATED)
                for filename, data in documents.items():
                    bundle.writestr(zipfile.ZipInfo(filename), data, zipfile.ZIP_DEFLATED)
        else:
            with (archive.open("xb") as raw,
                  gzip.GzipFile(filename="", mode="wb", fileobj=raw, mtime=0) as compressed,
                  tarfile.open(fileobj=compressed, mode="w") as bundle):
                info = tarfile.TarInfo(name)
                info.mode = 0o755
                info.size = binary.stat().st_size
                with binary.open("rb") as source:
                    bundle.addfile(info, source)
                for filename, data in documents.items():
                    info = tarfile.TarInfo(filename)
                    info.size = len(data)
                    bundle.addfile(info, io.BytesIO(data))
        return archive


def manifest_bytes(directory, names):
    lines = []
    for name in sorted(names):
        with (directory / name).open("rb") as source:
            checksum = hashlib.file_digest(source, "sha256").hexdigest()
        lines.append(f"{checksum}  {name}\n")
    return "".join(lines).encode("ascii")


def check_inventory(directory, names, creating=False):
    expected = set(names) | {MANIFEST}
    paths = list(directory.iterdir())
    actual = {p.name for p in paths}
    missing = expected - actual
    if creating:
        missing.discard(MANIFEST)
    if missing or actual - expected or any(p.is_symlink() or not p.is_file() for p in paths):
        raise ValueError(f"invalid release inventory: missing {sorted(missing)}, unexpected {sorted(actual - expected)}")


def missing_assets(directory, names, version, release):
    """Only allow retries when every existing asset matches the verified local bytes."""
    if release["draft"] is not True or release["tag_name"] != version:
        raise ValueError("expected an unpublished draft for this tag")
    missing = set(names) | {MANIFEST}
    for asset in release["assets"]:
        name = asset["name"]
        if name not in missing or asset["state"] != "uploaded":
            raise ValueError(f"unexpected, duplicate or incomplete asset: {name}")
        with (directory / name).open("rb") as source:
            digest = hashlib.file_digest(source, "sha256").hexdigest()
        if asset.get("digest") != "sha256:" + digest:
            raise ValueError(f"draft digest mismatch: {name}")
        missing.remove(name)
    return sorted(missing)


def check_asset_guards(directory, names, version):
    check_inventory(directory, names)
    extra = directory / "unexpected.txt"
    extra.write_text("extra", encoding="utf-8")
    try:
        check_inventory(directory, names)
    except ValueError:
        pass
    else:
        raise AssertionError("accepted unexpected local file")
    extra.unlink()
    assets = [{"name": name, "state": "uploaded",
               "digest": "sha256:" + hashlib.sha256((directory / name).read_bytes()).hexdigest()}
              for name in [*names, MANIFEST]]
    draft = {"tag_name": version, "draft": True, "assets": assets}
    if missing_assets(directory, names, version, draft):
        raise AssertionError("complete draft rejected")
    if missing_assets(directory, names, version, dict(draft, assets=assets[:-1])) != [MANIFEST]:
        raise AssertionError("incomplete draft accepted")
    for bad in (dict(draft, draft=False), dict(draft, tag_name="other"),
                dict(draft, assets=assets + [assets[0]]),
                dict(draft, assets=[dict(assets[0], name=extra.name)]),
                dict(draft, assets=[dict(assets[0], state="starter")]),
                dict(draft, assets=[dict(assets[0], digest="sha256:wrong")])):
        try:
            missing_assets(directory, names, version, bad)
        except ValueError:
            continue
        raise AssertionError("accepted invalid draft")


def check_manifest(directory, names):
    if (directory / MANIFEST).read_bytes() != manifest_bytes(directory, names):
        raise ValueError("archive SHA-256 checksums do not match the manifest")


def extract_binary(archive, directory, documents):
    if archive.suffix == ".zip":
        binary = directory / "vt.exe"
        with zipfile.ZipFile(archive) as bundle:
            if bundle.namelist() != [binary.name, *documents]:
                raise ValueError("unexpected ZIP members")
            for filename, data in documents.items():
                if bundle.read(filename) != data:
                    raise ValueError(f"incorrect packaged {filename}")
            binary.write_bytes(bundle.read(binary.name))
    else:
        binary = directory / "vt"
        with tarfile.open(archive, "r:gz") as bundle:
            members = bundle.getmembers()
            if bundle.getnames() != [binary.name, *documents] or not all(m.isfile() for m in members):
                raise ValueError("unexpected tar members")
            for filename, data in documents.items():
                with bundle.extractfile(filename) as source:
                    if source.read() != data:
                        raise ValueError(f"incorrect packaged {filename}")
            for member in members:
                expected = 0o755 if member.name == binary.name else 0o644
                if member.mode != expected:
                    raise ValueError(f"incorrect packaged permissions for {member.name}")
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
        binary = extract_binary(archive, root, release_documents("/".join(go_target())))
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
        database = (root / ".veritrellis/state.db").as_uri() + "?mode=ro"
        with closing(sqlite3.connect(database, uri=True)) as db:
            if (db.execute("PRAGMA application_id").fetchone() != (0x5654524C,) or
                    db.execute("PRAGMA user_version").fetchone() != (16,)):
                raise ValueError("packaged CLI initialized an unexpected storage layout")
        if "REQ-001" not in vt("scan"):
            raise ValueError("packaged CLI did not discover the sample requirement")
        vt("requirements", "import", "--apply")
        status = json.loads(vt("status", "--format", "json"))
        if [item["id"] for item in status["requirements"]] != ["REQ-001"]:
            raise ValueError("packaged CLI did not report the imported requirement")
        probe_mcp(binary, root)


def write_test_tar(archive, documents, modes=None):
    with tarfile.open(archive, "w:gz") as bundle:
        for filename, data in {"vt": b"test", **documents}.items():
            info = tarfile.TarInfo(filename)
            info.mode = (modes or {}).get(filename, 0o755 if filename == "vt" else 0o644)
            info.size = len(data)
            bundle.addfile(info, io.BytesIO(data))


def check_invalid_documents(output):
    documents = release_documents("/".join(go_target()))
    for data in (b"", b"  \r\n", b"\xef\xbb\xbf "):
        path = output / "LICENSE"
        path.write_bytes(data)
        try:
            project_license(path)
        except ValueError:
            pass
        else:
            raise AssertionError("accepted blank project license")
    for name in documents:
        for replacement in (None, b"changed"):
            entries = dict(documents)
            if replacement is None:
                del entries[name]
            else:
                entries[name] = replacement
            for suffix in (".zip", ".tar.gz"):
                archive = output / ("invalid" + suffix)
                if suffix == ".zip":
                    with zipfile.ZipFile(archive, "w") as bundle:
                        bundle.writestr("vt.exe", b"test")
                        for filename, data in entries.items():
                            bundle.writestr(filename, data)
                else:
                    write_test_tar(archive, entries)
                try:
                    extract_binary(archive, output, documents)
                except ValueError as exc:
                    expected = "unexpected" if replacement is None else f"incorrect packaged {name}"
                    if not str(exc).startswith(expected):
                        raise
                else:
                    raise AssertionError(f"accepted invalid {name} in {suffix}")

    for changed, mode in (("vt", 0o111), ("vt", 0o777), ("LICENSE", 0), ("THIRD_PARTY_NOTICES.txt", 0o755)):
        archive = output / "bad-mode.tar.gz"
        write_test_tar(archive, documents, {changed: mode})
        try:
            extract_binary(archive, output, documents)
        except ValueError as exc:
            if str(exc) != f"incorrect packaged permissions for {changed}":
                raise
        else:
            raise AssertionError(f"accepted invalid permissions for {changed}")


def self_test():
    version, commit = "v0.0.0", "0" * 40
    with tempfile.TemporaryDirectory() as temporary:
        output = Path(temporary)
        archive = package_binary(version, commit, output, "/".join(go_target()))
        smoke_test(archive, version, commit)
        with tempfile.TemporaryDirectory() as invalid:
            check_invalid_documents(Path(invalid))
        names = [archive.name]
        (output / MANIFEST).write_bytes(manifest_bytes(output, names))
        check_manifest(output, names)
        check_asset_guards(output, names, version)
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
    for name in ("package", "smoke", "manifest", "verify", "draft"):
        command = commands.add_parser(name)
        if name == "draft":
            command.add_argument("--allow-missing", action="store_true")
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
    check_inventory(args.directory, names, creating=args.command == "manifest")
    if args.command == "manifest":
        (args.directory / MANIFEST).write_bytes(manifest_bytes(args.directory, names))
    else:
        check_manifest(args.directory, names)
        if args.command == "draft":
            missing = missing_assets(args.directory, names, args.version, json.load(sys.stdin))
            if missing and not args.allow_missing:
                parser.error(f"missing draft assets: {missing}")
            for name in missing:
                print(args.directory / name)


if __name__ == "__main__":
    main()
