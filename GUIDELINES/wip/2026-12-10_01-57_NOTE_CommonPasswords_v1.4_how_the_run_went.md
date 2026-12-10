# NOTE CommonPasswords v1.4: how the run went

On AP CommonPasswords v1.4, 2026-12-10: Blocks 3 and 4.
Blocks 1 and 2 are recorded in the plan.

## Block 3, Ask

Merged with #612.
Two calls the plan did not make:
a second submit while the question shows counts as Try again,
and System info shows a badge besides the line where the server cannot check.

## Block 4, Order

Built by D14-B; the review found one fault, the focus lost to the page where a
refused Try again took no field, fixed with its test.
The new test of a closed form found one besides:
a user's panel folded while the question showed still showed it when opened
again.

Run: `make ui`, `make ui-check`, the idioms guard,
`GUIDELINES/shared/tools/check`,
and `test_password_rule.py`, `test_password_names.py`, `test_users.py` and
`test_first_owner.py` in all four cases;
the first of them again after the focus's fix.

## Dropped, by the owner's D14-B

- A screen reader may read the question twice (not tried).
- The CHANGELOG does not say that a server under `GODEBUG=fips140=only` takes a
  common password through the API.

## Seen on the way, not this plan's

As they were before it:

- an empty current password is refused only by the server, after the question
  where there is one;
- a name of spaces alone in Add a user is refused only by the server;
- going to another page and back leaves the question standing.
