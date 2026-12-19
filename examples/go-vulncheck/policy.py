"""Dependency policy for VeriTrellis's own Go module, as a vt pytest check.

The test fails (vt FAILED) when the module calls a vulnerable function and
names the findings. A scanner that cannot run or returns output that does not
add up fails the fixture instead, which vt records as ERROR.
"""
import pytest

from vulncheck import HERE, scan


@pytest.fixture
def report():
    return scan(HERE.parents[1])


def test_go_module(report):
    assert report["packages"], "no dependencies scanned"
    assert not report["findings"], report["findings"]
