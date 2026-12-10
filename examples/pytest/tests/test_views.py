import pytest


@pytest.mark.parametrize("view", ["compact", "expanded"])
def test_restore(view):
    assert view == "compact"


@pytest.mark.skip(reason="Example of a deliberately omitted check")
def test_skipped():
    raise AssertionError("This test must be skipped")


@pytest.mark.xfail(reason="Example of a known limitation")
def test_expected_failure():
    assert False


@pytest.fixture
def unavailable_view():
    raise RuntimeError("The test fixture is unavailable")


def test_setup_error(unavailable_view):
    assert unavailable_view
