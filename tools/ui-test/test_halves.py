# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The suite's halves (UI_TEST_HALF, conftest.py; AP SteadyTests,
Block 22): CI runs each case in two jobs, a half each, and every test of
the suite runs in exactly one of them, a test file added later too.

The suite is collected three times, whole and as each half, in all four
cases, in a process of its own, as run.sh's pytest collects it, without
the caller's PYTEST_ADDOPTS, so that a -k selects nothing away. It runs
in one case, 1100-en, since it collects all four whatever its own."""
import os
import subprocess
import sys
from collections import Counter
from pathlib import Path

import pytest

from helpers import scaled

HERE = Path(__file__).resolve().parent
# What the collections leave as they find it: the caller's selection,
# its repeat, its seed and its case or half.
LEFT_OUT = ("PYTEST_ADDOPTS", "UI_TEST_CASES", "UI_TEST_HALF", "UI_TEST_REPEAT", "UI_TEST_SHUFFLE")


def collected(half):
    """The test ids the suite collects, in all four cases: the whole
    where half is None, else that half's."""
    env = {k: v for k, v in os.environ.items() if k not in LEFT_OUT}
    if half is not None:
        env["UI_TEST_HALF"] = str(half)
    run = subprocess.run([sys.executable, "-m", "pytest", "--collect-only", "-q", "-p", "no:cacheprovider"],
                         cwd=HERE, env=env, capture_output=True, text=True, timeout=scaled(180))
    assert run.returncode == 0, f"the collection of half {half} failed ({run.returncode}):\n{run.stdout[-3000:]}\n{run.stderr[-3000:]}"
    ids = [line for line in run.stdout.splitlines() if "::" in line]
    assert len(ids) == len(set(ids)), f"half {half} collects a test twice"
    return set(ids)


@pytest.mark.cases("1100-en")
def test_every_test_runs_in_exactly_one_half(case):
    """Each test of the whole suite is in one half and not in the other,
    neither half holds one the whole has not, and each holds some of the
    parts guard's tests, which conftest.py's HALVES_BY_TEST deals out one
    by one."""
    whole, first, second = collected(None), collected(1), collected(2)
    assert whole, "the suite collects no test"
    both = first & second
    assert not both, f"{len(both)} test(s) in both halves, such as {sorted(both)[:3]}"
    neither = whole - first - second
    assert not neither, f"{len(neither)} test(s) in neither half, such as {sorted(neither)[:3]}"
    extra = (first | second) - whole
    assert not extra, f"{len(extra)} test(s) in a half that the whole does not hold, such as {sorted(extra)[:3]}"
    per_file = [Counter(i.split("::", 1)[0] for i in half) for half in (first, second)]
    for name in ("test_parts_guard.py",):
        assert per_file[0][name] and per_file[1][name], f"{name}'s tests are dealt to both halves, not {per_file[0][name]} and {per_file[1][name]}"
    print(f"{len(whole)} tests: {len(first)} in the first half, {len(second)} in the second")
