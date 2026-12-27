"""Compare Go set-mode profiles from the two read-only coverage jobs."""

import re
import sys
from pathlib import Path


def read_profile(directory):
    config = (directory / "config.txt").read_text().splitlines()
    if len(config) != 4 or not all(config):
        raise ValueError("missing configuration")
    blocks = {}
    files = set()
    with (directory / "coverage.out").open() as profile:
        if profile.readline().strip() != "mode: set":
            raise ValueError("unsupported coverage mode")
        for line in profile:
            match = re.fullmatch(r"(.+):([0-9]+\.[0-9]+,[0-9]+\.[0-9]+) ([0-9]+) ([01])", line.rstrip())
            if not match:
                raise ValueError("invalid coverage block")
            name, span, size, hit = match.groups()
            files.add(name)
            # -coverpkg can emit a block once per test binary. Set mode
            # counts it once and treats any hit as covered.
            key = name, span
            size = int(size)
            previous, covered = blocks.get(key, (size, False))
            if previous != size:
                raise ValueError("inconsistent duplicate block")
            blocks[key] = size, covered or hit == "1"
    total = sum(size for size, _ in blocks.values())
    if not total:
        raise ValueError("empty scope")
    hits = sum(size for size, hit in blocks.values() if hit)
    return config, files, hits, total


def report(root):
    print("## Cross-package statement coverage (advisory)\n")
    print("| Revision | Covered | Measured | Coverage |")
    print("| --- | ---: | ---: | ---: |")
    profiles = []
    for side in ("base", "head"):
        try:
            profile = read_profile(root / ("coverage-" + side))
        except (OSError, ValueError):
            print(f"| {side} | unavailable | — | — |")
            continue
        profiles.append(profile)
        _, _, hits, total = profile
        print(f"| {side} | {hits} | {total} | {hits / total:.2%} |")
    print()
    if len(profiles) != 2:
        print("Comparison unavailable. Check measurement jobs for missing or invalid profiles.")
        return
    (config, files, hits, total), (new_config, new_files, new_hits, new_total) = profiles
    if config != new_config:
        print("Comparison unavailable. Go version, platform or CGO settings differ.")
        return
    delta = 100 * (new_hits / new_total - hits / total)
    print(f"Change {delta:+.2f} percentage points. Covered statements {new_hits - hits:+d}, "
          f"measured statements {new_total - total:+d}.")
    print(f"Files only in base {len(files - new_files)}, only in head {len(new_files - files)}.")
    if new_hits * total < hits * new_total:
        print("\nCoverage decreased. Review both the covered count and the measured scope.")


if __name__ == "__main__":
    report(Path(sys.argv[1]))
