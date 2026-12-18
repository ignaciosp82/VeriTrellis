"""Write a JUnit XML report from inside the isolated container.

vt passes the per-run report directory as {report_dir} and VT_JUNIT_REPORT_DIR.
The case fails when that directory is inside the worktree or already holds a
report, and no report is written at all when the directory does not exist.
"""

import os
from pathlib import Path
import sys
from xml.sax.saxutils import quoteattr

CLASSNAME = "examples.isolation.junit_check"
NAME = "report_leaves_through_report_dir"


def problems(report_dir):
    workspace = Path.cwd().resolve()
    found = []
    if os.environ.get("VT_JUNIT_REPORT_DIR") != str(report_dir):
        found.append("{report_dir} and VT_JUNIT_REPORT_DIR disagree")
    if not report_dir.is_absolute():
        found.append("the report directory is relative")
    resolved = report_dir.resolve()
    if resolved == workspace or workspace in resolved.parents:
        found.append("the report directory is inside the worktree")
    if any(report_dir.iterdir()):
        found.append("the report directory is not empty")
    return found


def main(argv):
    report_dir = Path(argv[1])
    # Command output must not reach the report archive that vt reads on stdout.
    print("<testsuite><testcase classname='noise' name='stdout'/></testsuite>")
    found = problems(report_dir)
    failure = f"<failure message={quoteattr('; '.join(found))}/>" if found else ""
    (report_dir / "isolation.xml").write_text(
        f'<testsuite name="isolation" tests="1" failures="{int(bool(found))}">'
        f"<testcase classname={quoteattr(CLASSNAME)} name={quoteattr(NAME)}>{failure}</testcase>"
        "</testsuite>\n",
        encoding="utf-8",
    )
    return 1 if found else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
