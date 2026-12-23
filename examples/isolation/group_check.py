"""Write two JUnit XML cases from one process inside the isolated container.

The Docker self-verification maps each case to its own check of a profile with
group_by_command, so both results must come from the same launch.
"""

import os
from pathlib import Path
import sys

CLASSNAME = "examples.isolation.group_check"


def main(argv):
    launch = Path("launched")
    first = not launch.exists()
    launch.touch()
    cases = {"first_case": first, "second_case": first and Path(argv[1]) == Path(os.environ["VT_JUNIT_REPORT_DIR"])}
    body = "".join(
        f'<testcase classname="{CLASSNAME}" name="{name}">{"" if passed else "<failure/>"}</testcase>'
        for name, passed in cases.items()
    )
    (Path(argv[1]) / "group.xml").write_text(f'<testsuite name="group">{body}</testsuite>\n', encoding="utf-8")
    return 0 if all(cases.values()) else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv))
