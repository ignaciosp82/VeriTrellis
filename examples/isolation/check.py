import os
from pathlib import Path


assert os.getuid() == 65532, "the check must be unprivileged"
assert set(os.listdir("/sys/class/net")) == {"lo"}, "network access is available"
assert "VT_HOST_ONLY" not in os.environ, "host environment reached the check"
assert not Path(".git").exists(), "Git metadata reached the check"
assert not Path(".veritrellis").exists(), "host verification state reached the check"
assert not Path("host-only.txt").exists(), "an ignored host file reached the check"

mounts = [line.split() for line in Path("/proc/self/mountinfo").read_text().splitlines()]
root_mount = next(mount for mount in mounts if mount[4] == "/")
work_mount = next(mount for mount in mounts if mount[4] == "/work")
assert "ro" in root_mount[5].split(","), "the root filesystem is writable"
assert work_mount[work_mount.index("-") + 1] == "tmpfs", "the workspace is not temporary"

status = dict(
    line.split(":", 1)
    for line in Path("/proc/self/status").read_text().splitlines()
    if ":" in line
)
assert int(status["CapEff"].strip(), 16) == 0, "effective capabilities were retained"
assert status["NoNewPrivs"].strip() == "1", "the process can acquire privileges"

cgroups = Path("/sys/fs/cgroup")
if (cgroups / "cgroup.controllers").exists():
    assert (cgroups / "memory.max").read_text().strip() == str(512 * 1024**2)
    assert (cgroups / "pids.max").read_text().strip() == "64"
    quota, period = (cgroups / "cpu.max").read_text().split()
    assert int(quota) == int(period)

Path("container-only.txt").write_text("This file must disappear with the container.")
