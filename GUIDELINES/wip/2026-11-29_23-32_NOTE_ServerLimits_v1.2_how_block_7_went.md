# NOTE ServerLimits v1.2: how Block 7 went

The run of AP ServerLimits v1.2's Block 7, from the owner's
"EXEC D19-B after the merge fix" of 2026-11-29, with D21-A and D22-A.

## The run

- First the merge fix: #528 showed a conflict once Block 4 had merged by its own
  merge commit, which left the branch two merge bases with main;
  `git merge-tree` found the merge clean, and a merge of main cleared it.
  A second merge brought v1.2, which Block 7's commit cites.
- Block 7 was built by Block 6's builder on #528's branch, read by Block 6's
  second reader, reworked once, and committed here, signed;
  #528 is now named Blocks 6 and 7.

## Where it went differently from the plan

- **The code** is `capability_required_to_set`,
  where the plan gave `setting_needs_capability` as an example:
  it joins `capability_required_to_give` and `capability_required_to_create`.
  Its text is in the six tables, since every declared code has one,
  though no page meets this one.
- **A refused `PUT`** writes none of its keys, but leaves its audit row
  ("refused") and its command row: the attempt to clear the audit is
  recorded.
- **Every way in** was checked: the owner's key, a user's token,
  an integration (its narrower set of capabilities counts),
  and a server without users, which takes the key.
- **Beyond the plan's documents:** the capability table's `audit` and
  `settings` rows, and the OpenAPI file's description of the route.

## Found on the way

- In Block 6's worktree, whose `GUIDELINES/shared` is empty,
  a `git read-tree` into a scratch index without
  `-c submodule.recurse=false` failed half-way and deleted five files the merge
  had brought from the work tree; the index held the clean merge,
  and the files were restored from it before the merge was committed.

## What is open

- #528, for the owner to merge.
- The plan's retirement, at the owner's word, with roadmap item 6 pruned.
