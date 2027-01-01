# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The suite's shards (UI_TEST_SHARD, conftest.py's SHARDS; AP
SteadyTests, Block 22): CI runs each case in SHARDS jobs, a shard each,
and every test of the suite runs in exactly one of them, a test file
added later too.

The suite is collected SHARDS + 1 times, whole and as each shard, in all
four cases, in a process of its own, as run.sh's pytest collects it,
without the caller's PYTEST_ADDOPTS, so that a -k selects nothing away.
It runs in one case, 1100-en, since it collects all four whatever its
own. The number of shards is conftest.py's SHARDS alone; ci.yml's matrix
(shard: [ 1, 2, 3 ]) and its job names ("/3") mirror it, and the guard
below reads them, so that a change of one without the other fails here."""
import os
import re
import subprocess
import sys
from collections import Counter
from pathlib import Path

import pytest

from conftest import SHARDS
from helpers import scaled

HERE = Path(__file__).resolve().parent
CI = HERE.parents[1] / ".github/workflows/ci.yml"
# What the collections leave as they find it: the caller's selection,
# its repeat, its seed and its case or shard.
LEFT_OUT = ("PYTEST_ADDOPTS", "UI_TEST_CASES", "UI_TEST_HALF", "UI_TEST_SHARD", "UI_TEST_REPEAT", "UI_TEST_SHUFFLE")


def collected(shard):
    """The test ids the suite collects, in all four cases: the whole
    where shard is None, else that shard's."""
    env = {k: v for k, v in os.environ.items() if k not in LEFT_OUT}
    if shard is not None:
        env["UI_TEST_SHARD"] = str(shard)
    run = subprocess.run([sys.executable, "-m", "pytest", "--collect-only", "-q", "-p", "no:cacheprovider"],
                         cwd=HERE, env=env, capture_output=True, text=True, timeout=scaled(180))
    assert run.returncode == 0, f"the collection of shard {shard} failed ({run.returncode}):\n{run.stdout[-3000:]}\n{run.stderr[-3000:]}"
    ids = [line for line in run.stdout.splitlines() if "::" in line]
    assert len(ids) == len(set(ids)), f"shard {shard} collects a test twice"
    return set(ids)


@pytest.mark.cases("1100-en")
def test_every_test_runs_in_exactly_one_shard(case):
    """Each test of the whole suite is in one shard and in no other, no
    shard holds one the whole has not, and each holds some of the parts
    guard's tests, which conftest.py's SHARDED_BY_TEST deals out one by
    one."""
    whole = collected(None)
    shards = [collected(k) for k in range(1, SHARDS + 1)]
    assert whole, "the suite collects no test"
    seen = Counter(i for shard in shards for i in shard)
    twice = sorted(i for i, n in seen.items() if n > 1)
    assert not twice, f"{len(twice)} test(s) in more than one shard, such as {twice[:3]}"
    neither = whole - set(seen)
    assert not neither, f"{len(neither)} test(s) in no shard, such as {sorted(neither)[:3]}"
    extra = set(seen) - whole
    assert not extra, f"{len(extra)} test(s) in a shard that the whole does not hold, such as {sorted(extra)[:3]}"
    per_file = [Counter(i.split("::", 1)[0] for i in shard) for shard in shards]
    for name in ("test_parts_guard.py",):
        held = [n[name] for n in per_file]
        assert all(held), f"{name}'s tests are dealt to every shard, not {held}"
    print(f"{len(whole)} tests: " + ", ".join(f"{len(shard)} in shard {k}" for k, shard in enumerate(shards, 1)))


@pytest.mark.cases("1100-en")
def test_ci_runs_the_shards_conftest_names(case):
    """ci.yml's UI test matrix lists the shards 1 to SHARDS and its job
    names end in "/SHARDS", as the shards conftest.py's SHARDS says: a
    shard no job runs would leave its tests untested, a job of a shard
    that is none would run the whole suite's, or stop at once."""
    text = CI.read_text(encoding="utf-8")
    lists = re.findall(r"^\s+shard: \[([0-9, ]*)\]\s*$", text, re.M)
    assert len(lists) == 1, f"ci.yml has {len(lists)} matrix lists of shards, not the UI test job's one"
    assert [int(n) for n in lists[0].split(",")] == list(range(1, SHARDS + 1)), \
        f"ci.yml's matrix runs the shards [{lists[0]}], conftest.py's SHARDS is {SHARDS}"
    names = re.findall(r"format\(', \{0\}/([0-9]+)', matrix\.shard\)", text)
    assert names == [str(SHARDS)], f"ci.yml's job name counts the shards as {names}, conftest.py's SHARDS is {SHARDS}"
    assert re.search(r"^\s+UI_TEST_SHARD: \$\{\{ matrix\.shard \}\}\s*$", text, re.M), "ci.yml does not pass the matrix's shard as UI_TEST_SHARD"
    assert "UI_TEST_HALF" not in text, "ci.yml still names UI_TEST_HALF, which stops a run"


@pytest.mark.cases("1100-en")
@pytest.mark.parametrize("name, value", [
    ("UI_TEST_HALF", "1"),
    ("UI_TEST_SHARD", "0"),
    ("UI_TEST_SHARD", str(SHARDS + 1)),
    ("UI_TEST_SHARD", "x"),
], ids=["the old name", "shard 0", "a shard too many", "no number"])
def test_a_wrong_variable_stops_the_run(case, name, value):
    """The old UI_TEST_HALF, a shard out of 1 to SHARDS and one that is
    no number stop the run at once, naming UI_TEST_SHARD, rather than
    running the whole suite where a part was meant."""
    env = {k: v for k, v in os.environ.items() if k not in LEFT_OUT}
    env[name] = value
    run = subprocess.run([sys.executable, "-m", "pytest", "--collect-only", "-q", "-p", "no:cacheprovider", "test_shards.py"],
                         cwd=HERE, env=env, capture_output=True, text=True, timeout=scaled(180))
    assert run.returncode != 0, f"{name}={value} did not stop the run:\n{run.stdout[-1500:]}"
    assert "UI_TEST_SHARD" in run.stderr + run.stdout, f"{name}={value} stopped the run without naming UI_TEST_SHARD:\n{run.stderr[-1500:]}"
    assert "::" not in run.stdout, f"{name}={value} collected tests:\n{run.stdout[-1500:]}"
