<!-- GENERATED FILE - DO NOT EDIT.
     Source: shared/_AGENTS.md + project/_CONTRACT.md
     Regenerate: GUIDELINES/shared/tools/sync-docs.sh
     Contract version: v3.34.0 -->


# AI Agent Guidelines (v3.34.0)

Core behavioral rules for AI agents working on this codebase.  
All agents MUST comply.
This document is intentionally concise;
refer to linked documents for extended guidance.

## Contents

<!-- BEGIN GENERATED CONTENTS - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
- AI Agent Guidelines (v3.34.0)
  1. Critical Behavioral Rules (STRICT)
    - 1.1 Gate Message Mechanism
    - 1.2 Action Plan (AP) Requirement
    - 1.3 Commit Confirmation Gate
    - 1.4 `undo_edit` Authorization (`ROLLBACK`)
    - 1.5 Safe File Edits
    - 1.6 Date Accuracy
  2. Instruction Precedence (STRICT)
    - 2.1 Rule Map & Canonical Owners (STRICT)
  3. Task Interpretation & Keywords
    - 3.1 First Response Contract
  4. User-Accessible Message Files (UAMF)
  5. Action Plan (AP)
    - 5.1 Format & Versioning
    - 5.2 Required Sections
    - 5.3 Persistence
    - 5.4 Notes
  6. Commit Policy (STRICT)
  7. Additional References
  8. Document Governance
- Massimo — Project Contract (v1.42.4)
  1. Project Facts
  2. Primary References
  3. Project-Specific Conventions
  4. Document Governance
<!-- END GENERATED CONTENTS -->

## 1. Critical Behavioral Rules (STRICT)

### 1.1 Gate Message Mechanism

- After sending a gate message, the agent MUST **stop** — no further actions,
  shell commands,
  or status updates are permitted until the user responds with a new `<issue_update>`.
- What a gate message is, and the Pause Latch and No-Input rules,
  are `GUIDELINES/shared/GATE_WORKFLOW.md` §3.
- The gate message MUST follow the **Universal Gate Template**
  (`GUIDELINES/shared/GATE_WORKFLOW.md` §4), which owns its fields.
- The gate MUST state, in the user's terms,
  **what each signal it offers will do**.
  A signal the user cannot predict the effect of is not consent.
  Which signals a gate offers, `EXEC+` and variants of the gate's own included,
  is `GUIDELINES/shared/GATE_WORKFLOW.md` §6.
- The signals are listed as text, at the end of the gate message itself.
  A runtime that can end a turn only through a tool call, as Roo's can,
  carries a short label there and nothing more:
  the gate is the text, and the tool is not where the choice is explained.
- A gate message is **brief**: what the user needs in order to decide,
  in plain short language.
  How the work went is not retold; `GUIDELINES/shared/GATE_WORKFLOW.md` §4.
- Its open decisions and notes are **numbered**,
  each decision with a recommended option, so that a short answer can name them.
- A gate message is the **only** valid way to request user confirmation.
  Echoing "waiting for input" via shell commands is a **violation** of this rule.
- A visual workflow diagram is available in `GUIDELINES/shared/GATE_WORKFLOW.md`.

### 1.2 Action Plan (AP) Requirement

- Every non‑trivial `[CODE]` task requires an Action Plan.
- Full AP format and versioning rules are defined in [§5](#5-action-plan-ap).
- Each AP revision MUST be written in `GUIDELINES/wip/` (§5.1)
  **before** any project writes.
- Unless the execution is directly authorized in the same user message -
  by an `EXEC`‑family keyword, or by `PLAN++`, which clears the plan gate -
  the AP MUST be presented as a **gate message** (see [§1.1](#11-gate-message-mechanism)).

### 1.3 Commit Confirmation Gate

- Before `git commit`, the agent MUST present a commit gate.
  [`GUIDELINES/shared/COMMIT.md`](GUIDELINES/shared/COMMIT.md) §7.1 states what it
  must contain, and §7.2 the commands that follow it.
- A run under `EXEC++` or `PLAN++` commits under that signal instead,
  within the scope it was given (COMMIT.md §7.1),
  and so does a signal that includes committing the plan's own files (§5.1).

### 1.4 `undo_edit` Authorization (`ROLLBACK`)

- A rollback action (calling `undo_edit`) requires explicit user authorization.
  `GUIDELINES/shared/GATE_WORKFLOW.md` §7.3 states what authorizes it and what the
  gate must say where authorization is absent.

### 1.5 Safe File Edits

- **Do not delete and recreate files** when making large changes.
  Instead, write the new content to a temporary file and atomically replace the
  original (`mv` on Linux/macOS, `Move-Item` on Windows).
  This preserves local IDE history.
- Temporary files SHOULD be placed in `GUIDELINES/temp/`,
  which is scratch: it may be deleted wholesale at any time.
  User-visible artifacts belong in `GUIDELINES/messages/`,
  which is durable and never purged,
  or in `GUIDELINES/wip/` while a plan rests on them (§4).
  Why `temp/` and `messages/` are siblings is in `GUIDELINES/README.md`.
- Always prefer history‑preserving edit tools (e.g., `apply_patch`,
  in‑place edits) over raw shell writes.
- **Never write into another agent session's worktree.**
  Sub-agents included: each session owns its own worktree.
  Where a file must reach another session's branch,
  commit it without a checkout:
  `git commit-tree`, or stage and commit in a bare clone.

### 1.6 Date Accuracy

- **Before writing any date** in a document, a commit message,
  a filename or a plan,
  run `date` (or the platform equivalent) to get the actual current date.
  Never estimate or assume what day it is.
  A wrong date in a plan or a commit message is not correctable without a rebase.

## 2. Instruction Precedence (STRICT)

1. Runtime/system rules (conflicts noted explicitly).
2. Direct user instruction (current session).
3. This document (the shared agent contract).
4. Local conventions

**IMPORTANT:**

- Writing a *new* [UAMF](#4-user-accessible-message-files-uamf),
  or scratch to `GUIDELINES/temp/` (§1.5),
  does NOT constitute a source-file edit, and is ALLOWED under every signal.
- In `GUIDELINES/wip/`, any signal MAY add a NOTE or an analysis,
  or rewrite a standing document (§4);
  all else there is for `PLAN+`, `PLAN++` and the `EXEC` family (§5.1).

### 2.1 Rule Map & Canonical Owners (STRICT)

| Need                                                                                      | Canonical location              |
|-------------------------------------------------------------------------------------------|---------------------------------|
| Gate lifecycle, execution signals, pause behavior, mixed-signal gate handling, `ERR` recovery, the Universal Gate Template | `GUIDELINES/shared/GATE_WORKFLOW.md` |
| Commit gate, commit message format and shape, changelog obligation, commit tooling | `GUIDELINES/shared/COMMIT.md`        |
| Test depth and commands                                                                   | `GUIDELINES/shared/lang/<language>/TESTING.md`       |
| Quality pass over changed source files, of any language                                   | `GUIDELINES/shared/QUALITY.md` |
| Lint/style commands and policy                                                            | `GUIDELINES/shared/lang/<language>/LINTING.md`       |
| Document governance rules and canonical history ownership                                 | `GUIDELINES/shared/GOVERNANCE.md`     |
| Agent-host command/tool-name conventions (Windows-hosted vs WSL-based, per-agent specifics) | `GUIDELINES/shared/ENVIRONMENTS.md`  |
| CI conventions: what the pipeline runs, in what order, and why                             | `GUIDELINES/project/CI.md` |
| AP requirements (`MUST`)                                                                  | this document §1.2 and §5      |

If overlap exists, follow the canonical owner document for that rule family.

## 3. Task Interpretation & Keywords

- **`ASK`** – Standalone: Send `<answer>` in [chat] mode.
  Combined with other keywords:
  include answer in new gate message (if task-relevant) or with the result of
  the gated action.
- **`PLAN`** – Investigate, and present the preliminary findings as a TL;DR gate
  (`GUIDELINES/shared/GATE_WORKFLOW.md` §7.1).
  It writes no plan; `PLAN+`, `PLAN++`, and `EXEC` on a task without one do.
  - **`PLAN+`** – Write the AP revision without a TL;DR gate (§5.1),
    and send the plan gate.
  - **`PLAN++`** – `PLAN+` with its gate cleared:
    it runs the scope the gate offering it stated,
    which the agent restates before it starts and adds nothing to;
    a retirement, a release or a push only where that gate stated it.
    Sent where no gate stated a scope, it runs the plan's blocks only.
- **`EVAL`** – Evaluate the proposals and questions in the message:
  weigh each, recommend with the reason,
  and say what is settled and what is still open.
  It writes no plan revision and resumes no work - mid-run included -
  whatever state the work is in:
  only an `EXEC`, `PLAN+` or `PLAN++` signal does.
  That is what makes a message carrying it safe to send.
  A long evaluation MAY go to a UAMF in `GUIDELINES/messages/`.
- **`EXEC`** – Execute gated action(s).
  The signals and their scope are `GUIDELINES/shared/GATE_WORKFLOW.md` §6.
  It commits the plan revision it runs under, and the NOTEs on it (§5.1).
- **`ROLLBACK`** – Authorize an `undo_edit` action (see
  [§1.4](#14-undo_edit-authorization-rollback)).
- **`ERR`** – Apply recovery protocol (detailed in `GUIDELINES/shared/GATE_WORKFLOW.md`).
- **`UAMF`** – Instructs agent to write a
  [UAMF](#4-user-accessible-message-files-uamf) message file.

Latest `<issue_update>` overrides earlier `<issue_description>`.

### 3.1 First Response Contract

- Non-trivial `[CODE]` task without inline `EXEC`:
  a TL;DR gate, as `PLAN` gives (§3);
  the plan is written when `PLAN+` or `PLAN++` asks for it.
- A reply to a plan gate that carries no keyword is an `EVAL`:
  its proposals and questions are weighed, and the plan is not revised
  until a `PLAN+` or `PLAN++` signal says so.
- If the same user message includes clear execution authorization (`EXEC` family):
  execute only the authorized scope.
  A non-trivial task with no plan yet gets one first,
  as `PLAN+` writes it (§5.1).
- Before `git commit`: always send a commit gate with full proposed commit message.

## 4. User-Accessible Message Files (UAMF)

An evaluation or analysis - a design comparison, a "should we adopt X" document,
a findings write-up - is **not** a pull request.
Write it to `GUIDELINES/messages/` (a UAMF, untracked, never cited)
or to `GUIDELINES/wip/` as `YYYY-MM-DD_HH-NN_ANALYSIS_<Name>_<slug>.md`
(committed only once an Action Plan rests on it),
so the owner reads it first;
the Action Plan then carries it into the repository.
Opening a PR for a document that only informs a decision is a violation of this rule.

A UAMF is a stored artefact, written for the user to read,
that follows strict rules:

- Its name begins with a timestamp, `YYYY-MM-DD_HH-NN_`,
  then describes its subject.
- It is **never overwritten**, a small fix (below) excepted.
  A revision is a new file,
  named with the time it is written and the same subject,
  the subject ending `_v2`, then `_v3`;
  the previous one stays where it is.
- Within the agent turn that writes it, the agent MAY still edit it:
  to fill in a copy of the previous revision it started from,
  or to correct a mistake it notices after writing.
  That ends once work based on it has started,
  or it has been presented to the user.
- **An Action Plan is not a UAMF** - it is revised in place,
  its history git's (§5.1) -
  **nor is a NOTE**, which is edited the same way (§5.4).
  Files in `messages/`, and analyses in `wip/`, are UAMFs.
- **Nor is a standing document** in `wip/`, below.

Where a file is written depends on what it is and how long it needs to live:

| Directory | Tracked | For |
|-----------|---------|-----|
| `GUIDELINES/messages/` | no  | the default: analyses and findings written for the user |
| `GUIDELINES/wip/`      | yes | each open Action Plan (§5), its NOTEs (§5.4), any analysis it rests on, and the project's standing documents |
| `GUIDELINES/temp/`     | no  | scratch that is not a UAMF at all |

**An analysis in `wip/`** is named `YYYY-MM-DD_HH-NN_ANALYSIS_<Name>_<slug>.md`,
`<Name>` that of the plan it rests on.
One in `messages/` that a plan comes to rest on is copied there,
keeping its timestamp; the original stays.
Its fate at retirement is `GUIDELINES/shared/COMMIT.md` §6;
one kept for another plan keeps its name.

**A standing document in `wip/`** is kept current rather than dated,
such as the handover a new session reads first.

- It is named without a timestamp, such as `HANDOVER.md`,
  and any undated `*.md` in `wip/` is one.
- It is rewritten in place, its history git's, and is not a UAMF.
- It is written under any signal (§2),
  and committed as any tracked file is, through the commit gate:
  alone, as `[UPDATE] wip: <name> <what>` (`GUIDELINES/shared/COMMIT.md` §6),
  or with the work it describes.
- It is no plan's, and no plan's retirement takes it.
  It retires at its owner's word, once no tracked document names it
  (`GUIDELINES/shared/COMMIT.md` §6).
- Another document names it by its path:
  `wip/<name>.md` from inside `wip/`,
  `GUIDELINES/wip/<name>.md` from anywhere else,
  so that `GUIDELINES/shared/tools/check-citations.sh` finds a name left behind.

**A small fix** may be made in place in any tracked document in `wip/`,
an analysis among them:

- a typo;
- a commit hash, replaced by the commit's summary line;
- a file name that stands in the way of a removal,
  replaced by the document's title.

It changes nothing a reader would act on.
It raises no version, adds no record and needs no consent,
nor a commit of the text before it.
No history is rewritten for it:
it is a new commit, or goes with the removal.

In an overlay - a guidelines root that is a repository of its own,
in a project that does not carry the guidelines -
tracked means tracked by the overlay,
and a plan is committed there (`GUIDELINES/shared/COMMIT.md` §7.3).

Citation rules follow from that, and they are absolute:

- **`messages/` is never cited.**
  Not from a document, not from a commit message, not from another UAMF.
  It is untracked: it exists in one working copy and nobody else can follow the reference.
- **`wip/` may be cited from another `wip/` document** — an Action Plan naming
  the analysis it rests on — **and from a commit message**,
  which is immutable and dated,
  so it names something that existed then and that git can still produce.
- **Nothing that outlives the change may cite either.**
  If a conclusion is worth citing from a contract,
  a shared document or a README, it belongs *in* that document.
- **A standing document is the exception.**
  A tracked document anywhere MAY name one by its path:
  its name carries no date, so the name holds as long as the file does.
  Every such name is removed before it retires.

## 5. Action Plan (AP)

### 5.1 Format & Versioning

- Title: `AP <Name> v<Major>.<Minor>: <2-5 word description>`,
  `<Name>` 1-3 PascalCase words naming its subject (e.g. `Bild`, `Mock`,
  `DecisionEngine`), never a signal of §3.
- Examples: `AP Bild v1.0: Extract decision functions`,
  `AP FilterFix v1.0: Fix type validation`.
- **One file:**
  `GUIDELINES/wip/YYYY-MM-DD_HH-NN_AP_<Name>_<slug>.md`,
  with the timestamp and slug of its first revision and no version in its name,
  so that a link to it, and a NOTE naming it, hold across its revisions.
  `<slug>` is lower-case words joined by `_`.
- **A name of its own:**
  commit messages cite a plan by `<Name>`, so it is one no retired plan used;
  `GUIDELINES/shared/tools/check-plans.sh` warns of one that was.
- **Revised in place** - each revision raises the version in the title
  and adds an entry to the append-only `Change History`;
  `git log -p -- <plan>` shows each revision's diff.
- **Minor** rises with every revision,
  **Major** where the plan changes direction or is replaced,
  its open points carried over.
  The same file then holds a new plan:
  a new TL;DR, Discussion, Analysis and Blocks,
  and a `Change History` restarted with an entry naming what it replaces
  and what it carries over.
  A new subject is a new plan, with a name of its own.
- **Every revision folds in the plan's NOTEs** (§5.4).
- **Edited on one branch** - the plan's, the one its work merges into;
  so are its NOTEs (§5.4).
- **Committed** - the one statement of when:
  - `PLAN+` and `PLAN++` commit an uncommitted revision before overwriting it;
  - `PLAN++` and every `EXEC`-family signal commit the revision they run:
    the first revision of a plan of several blocks in an `[UPDATE] APs:` commit
    of its own, before the run's first project write; any other in one,
    or in the block commit that first names it (`GUIDELINES/shared/COMMIT.md` §6);
  - a NOTE is committed before it is edited, or a revision folds it in;
  - **a gate's plan changes are one commit**:
    the revisions, NOTEs, analyses, registrations and retirements a run made
    SHOULD be one commit, made when the gate is sent,
    not one for each file (`GUIDELINES/shared/COMMIT.md` §6);
    a NOTE written within the run is committed once, at its end;
  - until then, a presented revision stays uncommitted.
- **Edited only before it is presented,** within the turn that writes it;
  after that, any change is the next revision, a small fix (§4) excepted.
- A NOTE (§5.4) is not a revision, and leaves the version as it is.
- A plan opened before this rule - a file per revision,
  the version in its name - stays in that form until it retires:
  its next revision is a new file, timestamped when written,
  with its first revision's slug, and the link (§5.3) is to its newest.
  Its earlier revision files are committed, where they are not,
  before its next one is written.

### 5.2 Required Sections

- **TL;DR**, first after the title:
  what the plan does and how, for a reader with half a minute.
  - One or two sentences;
    then bullets in telegram style - keywords, `→` from before to after,
    no sentence where a phrase does;
    then at most a few short paragraphs, or one table.
    Unlike a commit's `Key changes` (`GUIDELINES/shared/COMMIT.md` §3.2),
    these bullets are scanned, not read.
  - It SHOULD stay within about 150 words.
  - It MUST include `### Blocks`:
    every block of the Implementation Plan, numbered as there, one line each,
    and outside that budget.
  - It summarises and adds nothing.
    Where it and the body differ, the body holds.
  - Each revision rewrites it for the plan as it then stands.
- **Discussion** (if any)
- **Analysis**
- **Implementation Plan** (step‑by‑step;
  include a **Verification** checkpoint after each logical block)
- **Proposed commit message** (for changes since the session start or last commit)
- **Change History** (all previous version entries)

### 5.3 Persistence

- While a plan is open, every message the agent sends starts with a link to the plan,
  and to its NOTEs, so that nobody has to look for it:
  the plan the message concerns,
  or each open plan where it concerns none in particular.
- Write each AP revision in `GUIDELINES/wip/` before modifying any project files.
  When it is committed is §5.1; which commit carries it,
  `GUIDELINES/shared/COMMIT.md` §6.
  A commit that cites a plan git does not have would be citing nothing.
- Registering, noting and retiring an AP - which commit carries each,
  when a plan may retire, what stays reachable afterwards,
  and the MUST NOT retire on the agent's own judgement -
  is `GUIDELINES/shared/COMMIT.md` §6.
- **Session hygiene.**
  Each session registers, commits, retires and prunes its own plan items.
  It does not retire or amend another session's plans.
  Every gate message opens with a link to every open plan.
  Before a gate the worktree is at `origin/main` (or the plan's branch),
  so that absolute paths in the gate message exist on disk.

### 5.4 Notes

A NOTE records beside its plan, until the next revision,
what nothing else holds.

- Its **name** is `YYYY-MM-DD_HH-NN_NOTE_<Name>_v<X.Y>_<slug>.md`,
  in `GUIDELINES/wip/` beside the plan,
  where `<Name>` and `<X.Y>` are those of the plan revision it amends.
- Its **title** is `NOTE <Name> v<X.Y>: <slug words>`.
- It is **written** for what nothing else holds, and only for that:
  - a **deviation**: where the work went differently from the plan,
    where that matters;
  - a **decision** not carried out in the run that took it;
  - a **finding** left open.

  A decision carried out at once is named in its commit or pull request,
  such as `D4-A`, and a run that went as planned gets no NOTE.
  Where the plan's blocks change, it SHOULD be a new revision instead.
- It **holds** those and nothing else:
  no state of branches or pull requests, no CI runs,
  no account of what was built or how it was proved,
  which the commits and their texts hold.
  The completion gate names it (`GUIDELINES/shared/GATE_WORKFLOW.md` §7.7).
  A run's deviations MAY be collected in one NOTE, committed at its end,
  rather than one at each step.
- **Name a commit by its summary line, not its hash.**
  A hash in a NOTE or a plan body is opaque, unverifiable and lost once the
  branch is rebased or the history pruned.
  Use the commit's one-line summary instead:
  `"feat(api): Cache registry lookups"`.
- It is **edited in place**, its name and title kept,
  the previous text committed first (§5.1).
  A plan revision therefore normally needs one NOTE,
  added to until the next revision folds it in.
- It is edited **only on the plan's branch**,
  the one its work merges into.
  On any other branch a NOTE of its own is added, with a slug of its own,
  so that two branches never change one file.
  **A NOTE about a pull request's work is such a NOTE:**
  it is committed on the request's branch with the work it concerns,
  and merges with it, not as a commit on the plan's branch after the merge.
- Its **record** is a `File-revision-v1` trailer in the commit adding it,
  carrying the version its title names; an edit adds none.
- **The next revision folds it in**, as it does every NOTE of the plan,
  a Major revision included (§5.1):
  - what still binds goes into the body -
    a decision, a deviation that affects later work, a finding still open -
    and the rest is left to git;
  - its title goes into that revision's Change History entry;
  - its file is removed when the revision is written,
    and the removal committed with it.

  A NOTE no revision follows stays until its plan retires.
- A document that outlives the folding -
  an analysis, a NOTE of another plan -
  SHOULD name a NOTE **by its title**;
  a file name there is a small fix (§4).

## 6. Commit Policy (STRICT)

The rules are [`GUIDELINES/shared/COMMIT.md`](GUIDELINES/shared/COMMIT.md),
and an agent committing here is held to all of them:
§2 one functional change with its tests, §3 the message and its shape,
§4 the rules a tag carries, §5 the `CHANGELOG.md` obligation, §7 the gate,
the signals and the commands.

## 7. Additional References

Paths below use two placeholders,
substituted when this document is inlined into a project's `AGENTS.md`:
`GUIDELINES` is the project's agent directory and `GUIDELINES/shared` is
the shared guidelines submodule.
Their values come from `GUIDELINES/config.ini`.

- **This document, below** – project facts: paths, versions,
  exact test and lint commands.
  They are inlined here from the project's `project/_CONTRACT.md`.
- `GUIDELINES/shared/COMMIT.md` – commit workflow, gating,
  message and changelog policy.
- `GUIDELINES/shared/GATE_WORKFLOW.md` – gate lifecycle and `ERR` recovery protocol.
- `GUIDELINES/shared/ENVIRONMENTS.md` – agent-host command and tool-name conventions.
- `GUIDELINES/shared/GOVERNANCE.md` – document versioning and history rules.
- `GUIDELINES/shared/QUALITY.md` – the quality pass to run over every changed source file.
- `GUIDELINES/shared/lang/<language>/TESTING.md`, `LINTING.md` and,
  where the language has one, `CLI.md` – language baselines.
- `GUIDELINES/shared/tools/README.md`,
  `GUIDELINES/shared/tools/RUNTIME_TOOLS.md` – helper scripts and runtime tools.
- `GUIDELINES/project/CI.md` – CI conventions, if the project has any.

## 8. Document Governance

- Version updated on every change (SemVer).
- History follows `GUIDELINES/shared/GOVERNANCE.md` §1.2: one line per version,
  in the commit that made it.
- Drift-check: when a specialized rule document changes ownership semantics,
  update §2.1 in the same change.

---

# Massimo — Project Contract (v1.42.4)
What binds work in this project, for everyone working on it.
Inlined into `/AGENTS.md` for agents and into `GUIDELINES/README.md` for people,
so that the two cannot drift apart.

> `{{TODO: …}}` is a value you replace, braces and all.
> The other double-braced names, such as `Massimo`,
> are filled in when the documents are generated: leave them as they are.

## 1. Project Facts

> No absolute paths here.
> An agent is already inside the checkout,
> so the repository root is `git rev-parse --show-toplevel`;
> a checkout can live anywhere and this file is committed.
> Machine-specific values belong in `GUIDELINES/config.local.ini`,
> which is not tracked.

| Fact                  | Value |
|-----------------------|-------|
| Project name          | Massimo |
| Language(s)           | declared as `project.languages` in `GUIDELINES/config.ini`, kept honest by `GUIDELINES/shared/tools/detect-languages.sh --check` |
| Source directories    | `cmd/massimo/` (the command line and `serve`), `internal/` (the packages: `protocol/cube`, `cubelan`, `engine`, `server` with the web UI in `server/ui/`, `proxy`, `backup`, `store`, `update`, `install`, …), `packaging/` (unit files, plists, the installers' assets), `tools/ui-test/` (the Playwright smoke test), `tools/brand/` (the generator of the mark and every file made from it), `docs/` (the protocol findings, the API, the designs, the handovers) |
| Shipped-code paths    | declared as `project.shipped` in `GUIDELINES/config.ini` and listed below; kept honest by `GUIDELINES/shared/tools/changelog.sh check` (rule: `GUIDELINES/shared/COMMIT.md` §5) |
| Version manifest      | for the server none: the version is the nearest git tag's name (`packaging/version.sh`, baked in by `make`: `git describe`'s, off the nearest tag of the release line of `packaging/line` where it has one, else off the nearest tag, or, where that line is above the tag's, the line's own, `0.19.0-0.dev-4242-g1a2b3c4`); for the Android app `app/version.json`, the changelog's manifest (`GUIDELINES/config.ini`), its versionCode counted by `packaging/app-version.sh` and written by `make release` into the release commit (AP MobileApp, D12-A); a release is cut with `make release <flavour>`, the flavour `alpha`, `beta`, `rc` or `stable` (`BUMP=minor` for a feature, `BUMP=patch` for a fix of a stable release, `DRY=1` to see it first; `make build-release` is the build) on a clean `main` equal to `origin/main`, or on a maintenance branch `maint/<x.y>` equal to its `origin` copy for a release of x.y once `make freeze <x.y>` has cut it: `changelog.sh cut` moves `[Unreleased]` into the release's section in a `chore(release):` commit, tags it with that section as the message, and the branch and the tag are pushed atomically; CI tests the tag, releases it and then fast-forwards `release/<flavour>` to it; `docs/releasing.md`, "Versions and releases" |
| Test gate command     | `make ui` first, the web UI's bundle the server embeds (every Makefile target that compiles Go runs it), then `MASSIMO_ENV_FILE=/dev/null go test ./...` (the gate of `GUIDELINES/shared/lang/go/TESTING.md`; `make race`, `-race` for `internal/server`, `internal/store`, `internal/cubelan`, `internal/proxy`, `internal/serve`, `internal/announce`, `internal/notify`, `internal/engine`, `internal/cubeio` and `internal/certs`, is recommended, and CI's Race job runs it), then `make cross-check` (every platform compiles and links, and no binary is written; `make cross` is the build into `dist/`), and `make ui-test` for a change under `internal/server/ui/` (the pytest suite of `tools/ui-test/`, needs the Playwright venv, `tools/ui-test/README.md`; one test with `PYTEST_ADDOPTS='-k "<test name> and 390-de"' make ui-test`), and `make lan-test` for a change to discovery, the mDNS announcement (`internal/announce`), `discover` or the proxy's discovery answers (Docker with Compose v2, `tools/lan-test/README.md`), and `make target-test` for a change to a backup target, the SMB target against Samba and the S3 target against MinIO (Docker with Compose v2, `tools/target-test/README.md`), and `make app-emulator-test` for a change under `app/` or to what of the server the app drives (the sign-in and the login by key, a user's tokens, the connect page), where KVM is open to the user (the Android SDK's pinned emulator and image and JDK 17, `tools/app-emulator/README.md`, "What it needs"); CI's job Android emulator runs it in any case |
| Lint command          | `gofmt -l .` prints nothing and `go vet ./... && GOOS=windows go vet ./... && GOOS=darwin go vet ./...` exits 0, as `GUIDELINES/shared/lang/go/LINTING.md` requires per platform; `make actionlint` exits 0 for a change under `.github/` (actionlint pinned in `tools/actionlint/`, the `run:` scripts by shellcheck where it is installed, as CI's job is); `make ui-check` exits 0 for a change under `internal/server/ui/src/` (`tsc --noEmit`, then Biome's two hooks rules of `tools/ui-check/biome.jsonc`, TypeScript and Biome locked in `tools/ui-check/`, needs Node.js and npm, as CI's job UI types runs it); `govulncheck ./...` runs in CI for linux and windows; no other linter |
| Commit summary        | declared as `[commit]` in `GUIDELINES/config.ini` and shown below; held to it by `GUIDELINES/shared/tools/commit-msg.sh` (rule: `GUIDELINES/shared/COMMIT.md` §3.1) |

A commit touching any path listed below must carry a `CHANGELOG.md` bullet.
The list is generated from `project.shipped`,
so it cannot drift from what the check enforces - edit the config,
not this block:

<!-- BEGIN GENERATED SHIPPED-PATHS - do not edit; run "GUIDELINES/shared/tools/changelog.sh update-contract" -->
- `cmd/**`
- `internal/**`
- `packaging/**`
- `go.mod`
- `go.sum`
- `Makefile`
- `.github/**`
- `third_party/**`
- `app/**`
- `:!docs/**`
- `:!tools/**`
- `:!GUIDELINES/**`
- `:!*.md`
- `:!.gitignore`
- `:!.gitattributes`
- `:!.gitmodules`
- `:!LICENSE`
- `:!packaging/site/site.py`
- `:!packaging/site/doc.html.in`
- `:!packaging/site/docs.js`
- `:!packaging/site/site.css`
- `:!packaging/site/privacy.html`
- `:!packaging/line`
- `:!*_test.go`
- `:!internal/testkit/**`
- `:!internal/push/pushtest/**`
- `:!**/testdata/**`
- `:!packaging/apt/test.sh`
- `:!packaging/deb/test.sh`
- `:!packaging/deb/systemd-test.sh`
- `:!packaging/deb/systemd-cases.sh`
- `:!packaging/launchd/template-test.sh`
- `:!app/android/app/src/test/**`
- `:!app/android/app/src/androidTest/**`
- `:!app/ios/Tests/**`
<!-- END GENERATED SHIPPED-PATHS -->

A change touching only the paths listed below may skip the test suite:
no test reads them, and `GUIDELINES/shared/tools/fingerprint.sh` leaves them out
of the code fingerprint a CI gate compares.
None of them is shipped.
The list is generated from `[ci] untested` - edit the config, not this block,
and delete both where the project declares no such list:

<!-- BEGIN GENERATED UNTESTED-PATHS - do not edit; run "GUIDELINES/shared/tools/fingerprint.sh update-contract" -->
- `GUIDELINES/wip/**`
- `GUIDELINES/project/**`
- `AGENTS.md`
- `GUIDELINES/README.md`
- `CHANGELOG.md`
- `CHANGELOG.d/**`
- `LICENSE`
<!-- END GENERATED UNTESTED-PATHS -->

The commit form is generated from `[commit]` in `GUIDELINES/config.ini` -
edit the config, not this block:

<!-- BEGIN GENERATED COMMIT-FORM - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
Every commit summary opens as `config.ini`'s `[commit]` keys ask (COMMIT.md §3.1):
`format = conventional`, `component = required`, `keywords = conventional`, `attribution = assisted-by`.

- **Form:** `type(component): headline`, for example `feat(api): Cache registry lookups`.
- **Component:** required, but of a release and a merge: a name of letters, digits, `.`, `_`, `/` and `-`; behind a role's token, after a colon: `fix(security:api): Close a hole`.
- **An incompatible change:** `feat(api)!: Remove a call`, or a `BREAKING CHANGE:` trailer.
- **A plan's own commit:** `chore(aps): +Name v1.0` (COMMIT.md §6).
- **An agent's commit:** ends with `Assisted-by: AGENT_NAME:MODEL_VERSION` - the tool or harness, then the exact model id, e.g. `Assisted-by: claude-code:claude-opus-5-5` (COMMIT.md §3.3).

| Role | Opens with | For |
|------|------------|-----|
| task | `feat:`, `docs:`, `refactor:`, `perf:`, `test:`, `build:`, `ci:`, `revert:` | features, logic changes, documentation updates |
| fix | `fix:` | bug fixes |
| security | `fix(security):` | security fixes and hardening |
| cleanup | `style:` | formatting and layout only, no functional change |
| wip | `wip:` | an intermediate state; a non-wip commit follows |
| update | `chore:` | environment, dependency or test-config updates, plans |
| release | `chore(release):` | the version bump, made by changelog.sh cut |
| merge | `merge:` | a commit with more than one parent |
<!-- END GENERATED COMMIT-FORM -->

## 2. Primary References

- `/AGENTS.md` — runtime behavior contract, gating flow, action-plan workflow.
- `GUIDELINES/shared/lang/<language>/TESTING.md` and `LINTING.md` — language
  baselines for each language in `project.languages`;
  this file's facts table overrides their example commands.
- `GUIDELINES/shared/COMMIT.md` — commit workflow, gating, message policy.
- `GUIDELINES/shared/ENVIRONMENTS.md` — host/agent command conventions.
- `CONTRIBUTING.md` — repository-specific contributor conventions.

## 3. Project-Specific Conventions

The rules of the code and of the work on it;
the ones an agent trips over most come first:

- **Naming in conversation.**
  A MAX! thermostat is an RT (radiator thermostat) or a WT (wall thermostat),
  never "thermostat" alone, which could be either.
  In chat a room is named by its name, its Cube and its id,
  such as "<Cube> .25 room 5, <room name>";
  documents and plans give the ids alone,
  since real names appear only in the owner's pastes.
- **Secrets and identities.**
  No keys, IVs, tokens, real device names or real Cube serials in code,
  fixtures, documents or commit messages; placeholders such as `KEQ0000000`,
  and for a radio address `0a0101`:
  `tools/identifiers` fails `go test` on a serial, a MAC or a radio address
  that is not one, unless its `allowed.txt` names it with a reason.
  Keys, IVs and tokens are redacted in every printout, a log's included;
  real room and device names appear only in the owner's pastes.
  `.env`, backups and logs are gitignored.
  The checkout's `.env` points at real hardware,
  so tests and manual runs use `MASSIMO_ENV_FILE=/dev/null` or the fake Cube
  (`massimo fakecube`).
- **The Cube.**
  Protocol bytes are built only in `internal/protocol/cube` and tested against
  captured lines byte for byte;
  a command the hardware has not confirmed says so in its comment and in
  `docs/cube-protocol.md`.
  Hardware findings go into `docs/cube-protocol.md` the day they are made,
  with the date and the Cube firmware;
  the lessons of the hardware days are there ("Lessons from the hardware days")
  and in `packaging/README.md` ("Learnings").
  A Cube serves one LAN client at a time:
  commands go through the proxy of a running `serve`,
  never to a Cube another program holds (`-no-direct` refuses the direct fallback,
  `-direct` forces it); a radio write costs duty cycle (about 1.25 % each,
  36 s of air time an hour),
  so nothing is sent to a real Cube without the owner's go.
- **Go code.**
  The Go of `go.mod`, the standard library first.
  `gofmt` and `go vet` clean, and no `//nolint` outside `third_party/`.
  Every file opens with the SPDX line `AGPL-3.0-or-later` and the copyright line;
  JavaScript and CSS carry a one-line licence comment.
  A package comment says what the package is for;
  every exported symbol has a comment that is a sentence,
  an unexported helper one where its name does not say it.
  Errors are wrapped with context (`fmt.Errorf("serve: %w", err)`),
  a sentinel error lives in the package that defines the condition
  (`cubelan.ErrNotConnected`), an HTTP error goes through `fail(status, …)`;
  input never panics.
  Logging is `slog` key-value pairs: Info for an event a user wants in the log,
  Warn for anything the Cube refused, Error for what failed on our side,
  Debug for per-line traffic.
- **Tests** run against the fake Cube with the recorded greeting;
  none needs hardware or the network.
  A new API route gets a test that checks the exact line sent to the fake Cube,
  and `TestOpenAPICoversRoutes` fails when `docs/api-v1-openapi.yaml` and the
  routes differ.
  A test helper is extended or updated, always towards generalization,
  unless thorough reasons speak against it, and is never copied;
  a new one says why no helper of the kit could be extended
  (the shared rule is `GUIDELINES/shared/CODE_STYLE.md` §3 and `GUIDELINES/shared/lang/go/TESTING.md` §9).
  The kits are `tools/ui-test/helpers.py` and `conftest.py`,
  and `internal/testkit` with `cubewatch` and `storekit`;
  their lists are `docs/ui-testing.md` section 1 (the index)
  and `docs/testing.md` ("The kit"),
  and the guards (`tools/ui-test/idioms/`, `tools/helpers/`) refuse a copy
  and a name a list lacks.
  Beside the copy guard, `TestNoHandMadeRequests` of `tools/helpers` fails
  a request that a Go test builds by hand,
  in any of the five forms `docs/testing.md` lists,
  unless the line `// Built by hand, not through <helper>: <reason>`
  stands directly above it:
  a request goes through `testkit.Request` or a helper that sits on it,
  and stays by hand only with its reason.
  Before the first line of a test, its author reads `docs/testing.md`
  as far as "The kit by pattern"
  and looks the helper up by what the test needs ("Which helper do I need?"),
  not by a name guessed for it;
  a worktree whose `GUIDELINES/shared` is empty
  reads the shared rules from the main checkout.
  A flaky test's fix that is a pattern becomes a documented kit helper
  that every place of the pattern uses,
  the tests' front page (`docs/testing.md`) names it,
  and a local fix stays only where a sweep finds the pattern once.
  An agent's local `go test` outside `make` runs at `nice -n 10`,
  as the Makefile's test targets do (`TEST_NICE`, `docs/testing.md`);
  the emulator stays at normal priority.
- **The API.**
  A client needs a token: `MASSIMO_API_TOKEN` is the owner's key,
  every other user has one of their own (`docs/api-v1.md`, "Authentication");
  without one the API answers 401.
- **The web UI** is under `internal/server/ui/`, embedded with `go:embed`:
  the skeleton, the parts drawn into it, and the plain scripts.
  - **The skeleton** is `index.html` with the frames in `ui/partials/`
    (`uiPartials` in `ui.go`): the page's sections, the cards' frames,
    and the places the parts draw into.
    Its static texts take `data-i18n`, which `i18n.js` applies;
    no script writes one (`TestUINoHTMLInjection`).
  - **A part** is Preact with signals,
    in TSX under `internal/server/ui/src/<region>/`,
    bundled by `make ui` (esbuild as a Go tool,
    `tools/uibundle`) into `ui/parts.js`, which is not committed.
    Preact is vendored under `third_party/preact/`;
    no other library and no other build step.
    A part is built once per key and updated in place:
    data never replaces an element the user can hold.
    A field that shows stored data keeps a draft.
    A part that reads a signal reads everything it depends on as signals.
    A part gives the focus in the handler of the user's action (or in a timer
    that handler sets, where a listener of the page must run first:
    the click outside an open menu, which closes it), or in a layout effect,
    in the drawing that shows its place.
    A part calls `t()` and carries no `data-i18n`.
    Its shared elements come from `internal/server/ui/src/shared/`,
    which knows no region (`TestSharedPartsKnowNoRegion`):
    a region writes no copy of one,
    and the change that first needs one that is missing writes it there,
    with its row in `docs/ui-internals.md` ("How the page is built").
    `make ui-check` type-checks the parts and checks their hooks:
    a hook is called at the top of a part's drawing and is known by its name,
    and an effect lists what it reads or says why not in a `biome-ignore`
    comment with its reason.
    A file under `ui/src/` opens with the SPDX and copyright lines,
    then the `@file` header of `GUIDELINES/shared/lang/ts/LINTING.md` (`TestUIFileHeaders`);
    `make ui-check` is the parts' lint and `make ui-test` their test:
    they have no unit-test runner.
  - **The data are signals:**
    `state` of `app.js` and `themeState` of `theme.js` stay the plain scripts' objects,
    and `shared/data.ts` makes their fields signals;
    the connect page's model `conn` (`src/connect/state.ts`) has its data fields signals by `shared/adopt.ts`.
    A field of any of them is written whole, never in place (`TestStateWrittenWhole`):
    by the loads of `app.js` (the Cubes, the rooms, the settings,
    a sign-out's clearing), and beside them by `home.js` (a Cube found),
    `rooms.js` (a device's state), `header.js` (the server's answer,
    a new version),
    `login.js` (who is in) and `theme.js` and the scheme editor (the colour schemes);
    `docs/ui-internals.md` ("The data") names each field's.
    A part that draws from them follows them, and reads nothing again
    because they were written (`test_data_updates.py`).
    Who is in is `shared/me.ts`', the settings `state.settings`'.
    An answer that comes after a sign-out changes nothing:
    a part's request and a plain load take the session's number before it
    (`shared/session.ts`).
  - **The plain scripts** are the texts (`i18n.js`) and the theme (`theme.js`),
    applied before the page draws; the session,
    the sign-in by OPAQUE and through a provider, the first owner asked for,
    a running page held still behind the card the user opened,
    and the settings' pushes (`login.js`),
    with the providers' list (`providers.js`); the API, the settings, the loads,
    the stream and the page's start (`app.js`); what stays plain of the header:
    the radio budget, the server's clock, a Cube's link sign and word,
    the certificate's text and the version check (`header.js`);
    the home notice's facts and the Cubes found (`home.js`);
    the rooms' actions (`rooms.js`, `tiles.js`);
    the week programme editor (`week-program.js`) and its kit (`config.js`);
    the toast and the service worker (`notify.js`, `notifytext.js`, `sw.js`);
    and the connect page (`src/connect/`, the typed modules of its bundle,
    `connect-parts.js`, which `connect.html` loads after `i18n.js` and `components.js`),
    which draws its list, its cards, its sheets and a server's settings as parts
    and holds no `<template>`.
    A plain script builds an element with the builders of `components.js`
    and writes no copy of one (the week programme editor's own inputs
    aside; a server's Connection form and its tabs, the take-on's field,
    the ☰ and, on the connect page, the Add form and App settings
    are parts).
    It looks up the skeleton's ids alone (`TestUIPage`),
    and in the whole page only what every element of a kind shares,
    a part's too: the help slots of the cards' heads (`app.js`),
    the static texts (`applyI18n`,
    which finds none in a part) and the brand's marks (`brandMarks`,
    which passes over one a part has drawn);
    `TestUIPage` refuses any other `document.querySelector` of a plain script.
    A menu is one open at a time and closed by Escape and by a click outside:
    by `shared/popup.ts`, as every box that floats,
    the connect page's ☰ among them.
    Anything else of a part it is handed by the part,
    or reaches through `window.MassimoParts`,
    which is also the UI tests' one handle.
  - **Both**:
    no inline handlers, no `innerHTML`,
    API text only as text (`textContent`, in a part a JSX text child).
    A label with its control is the one row style, `.field`,
    or `.field.wide` for a control on a line of its own.
    Every icon-only control is labelled, and every control keyboard operable.
    Every text's key is in all six
    `ui/i18n/<lang>.json` (FR/IT/NL/PL machine-translated and marked);
    CSS variables for light and dark, phone width first (390 px),
    verified with `make ui-test` at 1100 and 390 px.
- **Documents move with the code**:
  the pages under `docs/admin/` for the command line,
  `docs/api-v1.md` and the OpenAPI file for every route,
  `packaging/` and `docs/update-windows.md` for the installers,
  `docs/use/web-*.md` and `docs/ui-internals.md` for the UI,
  `docs/roadmap.md` and the session handover, `GUIDELINES/wip/HANDOVER.md`
  (a standing document: rewritten in place, never dated),
  at the end of a session by the coordinating session only,
  but for what is done on the roadmap:
  each session prunes its own plan's done items,
  in the pull request that retires the plan;
  a session that finds a done item of no plan,
  or of a plan whose session is gone,
  asks the owner which session to send it to.
- **Branches and pull requests**:
  develop on `main` through pull requests the owner merges;
  `release/alpha` is the release branch, only ever fast-forwarded,
  by the release once it is out (`GUIDELINES/project/CI.md`,
  "Releases"); `release/devel` and `release/nightly` are tags, moved by CI.
  At a line's feature freeze `make freeze <x.y>` cuts `maint/<x.y>` from `main`
  and moves `packaging/line` on `main` to the next line, in one push;
  completions and fixes for x.y then target `maint/<x.y>`,
  every x.y release is cut there,
  and `main` opens for the next line.
  A fix is evaluated against every line that still releases (owner, 2026-12-18):
  it goes to the lowest line whose code has the fault,
  as a pull request into that `maint/<x.y>`,
  and is merged upward, line by line, into `main`;
  it is never merged to `main` first and then backported.
  What only `main` has is fixed on `main`.
  The pull request says which lines were checked.
  A fix of a test alone goes to a line only where that line's old test has the pattern.
  The session that merged into `maint/<x.y>`, or cut a release there,
  merges it upward into `main` with a `merge:` commit and pushes that
  straight away (AP MaintBranch, D1-A);
  an old maintenance branch releases nothing after the next freeze,
  but for a security fix (D3-A; the exception: the owner, 2026-12-23);
  such a release leaves the release branch, the formula and the site to the newer line's.
  A plan's own commits (its registration, revisions, NOTEs,
  analyses and retirement) go onto the branch its work merges into:
  `maint/<x.y>` while any of its blocks ship in x.y, `main` otherwise,
  and stay there: they reach `main` with the next upward merge made for
  another reason, or at the plan's retirement.
  No merge is made only to carry plan files,
  unless the plan is shared, that is, another session needs to read it
  from a branch other than the one it sits on:
  a plan commit then goes to the shared base branch straight away
  (`main`, `maint/<x.y>`, or the feature branch the sessions share,
  each session keeping its own sub-branch),
  and reaches `main` with that branch's own merge
  (owner, 2026-12-09, replacing D5-A and, for plan commits, D1-A);
  a plan open at the freeze is retired on `maint/<x.y>` where its work shipped in x.y.
  A branch merges `origin/main` before its pull request (merge,
  never rebase a stack),
  or `origin/maint/<x.y>` where that is its base.
  Commits are signed (SSH, the repository's git config);
  run `timeout 60 git commit …` because a locked key agent hangs instead of failing.
- **Hosts.**
  WSL 2 in NAT mode has no LAN broadcast and no inbound connections:
  `massimo discover`,
  the proxy and discovery answers from a `serve` in WSL do not work there;
  hardware work goes through the Raspberry Pi's `serve` or the Windows side.
  Windows executables run from WSL through interop and use Windows networking;
  elevation needs `gsudo` and the owner's UAC confirmation.
  The owner's Windows service, the Pi and the Mac are touched only on the
  owner's word in the session.

## 4. Document Governance

- This document follows the shared governance rules in `GUIDELINES/shared/GOVERNANCE.md`.
