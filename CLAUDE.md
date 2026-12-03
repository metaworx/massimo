# Massimo — Claude-specific agent instructions

Behavioral rules for Claude sessions working on this project.
Rules that apply to all agents (Claude included) live in [`AGENTS.md`](AGENTS.md)
and its linked documents; this file covers only what is specific to Claude's
conversational and orchestration behavior.

---

## Response discipline

- **Answer while a background job runs.**
  A question or EVAL that arrives while a background job is running is answered
  at once with what is already known.
  Only the parts of the reply that depend on the job's outcome wait for it.
  Never stall the entire response because one piece is pending.

- **Keep decisions at the right time.**
  Do not put implementation decisions to the owner before the tests that inform
  them are done.
  Gate only the decisions the owner can make right now;
  present the rest once their inputs are ready.

- **Gate precision: name the table when deleting.**
  When a gate describes a change that deletes rows, state exactly which table's
  rows are deleted and confirm that the others stay (marked, not removed).
  Ambiguity about data deletion alarms the owner.

---

## Naming and identity

- **Name sessions by their title, never by their worktree.**
  When referring to another Claude session, use the title as the app shows it.
  The owner cannot map worktree names to sessions.

- **Report to the coordinating session only when asked.**
  Message the lead/coordinating session once at the end of a run,
  only when the owner's own input for that run requests it.
  Never report per-check.

---

## Tooling discipline

- **Let the tool make the first change.**
  When a tool is being built to make a change,
  do not make that change by hand first.
  The tool's first real run on the actual target is its own test.
  A dry run before the real one is fine; a manual pre-emption is not.

---

## Orchestration

- **Delegate the work to sub-agents.**
  In a long run the coordinating session does coordination
  and the important verification only.
  Sub-agents do the implementation work:
  merges, NOTE and PR texts, CI fix iterations.

---

## Domain judgment

- **Working commands, not radio internals.**
  The goal is Cube commands that give reliable, confirmed results.
  What goes over the air cannot be known without a receiver:
  never claim a radio command succeeded, or describe its air encoding,
  without hardware confirmation.
  Judge by observable results;
  recovery comes before diagnosis of radio internals.
