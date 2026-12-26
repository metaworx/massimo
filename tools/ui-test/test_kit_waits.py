# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The kit's waits (helpers.py; docs/ui-testing.md, "Waits and cleanups"):
what they say where they give up."""
import pytest

from helpers import scaled, wait_until


@pytest.mark.cases("390-en")  # no layout is checked
def test_a_wait_that_gives_up_says_the_last_value(page, case):
    """wait_until that gives up returns a false value whose repr names the
    last value its expression gave and the wait's seconds; one that holds
    returns True."""
    gave = wait_until(page, "1 - 1", 0)
    assert not gave, "a wait that gave up is false"
    assert repr(gave) == f"NotHeld: the last value, after {scaled(0):g} s, was 0", "it names the value and the seconds"
    assert wait_until(page, "true", 0) is True, "a wait that held is True"
