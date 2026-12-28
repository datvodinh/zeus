# Project framework

How a project under `docs/projects/` is started, designed, planned, built and closed. It binds people and agents
alike. Where it disagrees with the root `AGENTS.md` or [docs/README.md](../README.md), those win and this page is
corrected.

A project is work that crosses lanes or takes more than a few days: a new feature across the broker and the apps, a
change to the wire contract, a move of data. A small change needs no project.

## Stages and gates

A project moves through six stages. Each stage ends at a gate, and the gate is ticked in the coding checklist with a
date before the next stage starts.

| Stage | Work | Gate |
| --- | --- | --- |
| 1. Start | Read the pages the work touches, create the folder, write the status header and the why | A row in [projects/README.md](README.md) |
| 2. Design | Findings with evidence, the proposed design, every question listed with a recommendation and a confidence score, an HTML prototype of every screen the project changes | The owner approves the spec and each prototype |
| 3. Plan | Constraints, phases, the test design, the release plan, the checklists, an answer to every question | The owner approves the plan; no question is open; no code before it |
| 4. Execute | Phase by phase: build, test, commit, pull request | Each phase's "done when" is met and ticked; every test item passes |
| 5. Release | The deployment checklist, one item at a time, each watched after it runs | Every item verified, or rolled back |
| 6. Finish | Current-state pages written, folder moved to `finished/` | A row in [finished/README.md](finished/README.md) naming what is left open |

A project with more than one phase repeats stages 4 and 5 for each phase.

## Stage 1: Start

1. Read [docs/README.md](../README.md), the pages under `product/` and `engineering/` the work touches, and the
   `AGENTS.md` of every top folder it changes.
2. Check `docs/projects/`, `stale/` and `finished/` for a project that already owns the work. Extending an active
   project is preferred to opening a second one. A finished project is reopened by moving its folder back out of
   `finished/`.
3. Create `docs/projects/<name>/`. The name is kebab-case and describes the outcome (`shared-logins`,
   `project-backup`).
4. Write the README's [status header](#status-header) and its "Why" section, then add the project's row to
   [projects/README.md](README.md).

## Folder layout

Every project has these files:

| File | Holds | Authoritative for |
| --- | --- | --- |
| `README.md` | The spec: why, findings, design, questions and their answers | The design and every decision |
| `plan.md` | Constraints, phases, order, the test design, the release plan | What is built in which phase |
| `coding-checklist.md` | One item per build task, grouped by phase, plus the stage gates | Build state |
| `test-checklist.md` | One item per test run | Test state |
| `deployment-checklist.md` | One item per production action, in order | Deploy state |

A feature-sized project (one or two lanes, a few days of work) may fold the three checklists into `plan.md` as
checkbox tasks. Any project may add:

| File or folder | Holds |
| --- | --- |
| `prototype/` | The HTML prototype of each screen the project changes, built from `design/tokens.json` |
| `research.md` | External sources, measurements, spikes |
| `bench/` | Benchmarks and their scripts |
| `<topic>-contract.md` | A wire or record shape fixed before both ends are built; it becomes `proto/` in the build |
| `raw/` | Raw evidence: logs, captures, exports. Ignored by git; the pages hold the totals |

Every file in the folder is linked from the project README's doc table. The repo's rules hold inside a project
folder too: diagrams are Mermaid, designs are HTML, no pictures or exported diagrams, and a script counts as source
for the structure check ([structure.md](../engineering/structure.md)).

## Stage 2: Design

The README is the spec. It is written so that a person who has not seen the code can approve it.

- **Findings come with evidence.** Each one names the file and lines at a commit, a measurement, or a recorded run.
  A claim about how the system behaves that was not checked is marked as a guess.
- **What stays.** Name what the design does not change, so a reviewer can see the edges.
- **Questions.** Every decision that is the owner's to make is a row: the options, a recommendation, a confidence
  score with its basis ("80%: measured on one Mac; changes if Linux differs"), and the answer once given. Product
  shape (a limit, a default, what a screen says) is always a question for a person, never an agent's guess.
- **Prototypes.** A project that changes a screen has an HTML prototype of it in `prototype/`, reviewed before app
  code is written. A later design change goes into the prototype first.
- **Contract.** A project that changes what the apps and the broker say to each other states the change to
  `docs/product/interaction-contract.md`, `proto/` or `design/` here, since that change is one pull request across every
  platform.
- **Research** done for the design stays in the project's `research.md`. A question with no build attached goes to
  [research/](../research/README.md) instead.

## Stage 3: Plan

`plan.md` turns the approved spec into phases. No production code is written before its gate.

- **Phases.** Each phase is something that can ship alone, with a "done when" that names the checks and test items.
- **Test design.** One row per behavior: what a caller observes, the end-to-end test that drives it (`e2e/go`,
  `e2e/web` or `e2e/apple`) and its command. Refusal paths get rows too. The daily run is what runs it ([ci.md](../engineering/ci.md#the-daily-run)). What no flow
  shows gets a unit test ([testing.md](../engineering/testing.md#rules)), and a bug fix also
  names its property test ([property-tests.md](../engineering/property-tests.md)).
- **Spikes.** A design that rests on something untested (what a harness CLI emits, whether a platform API does what
  the page says) tests it on a throwaway branch first. The result is recorded in the plan; the spike code is not
  merged.
- **Release plan.** What reaches users in which order (migrations, broker, daemon, web app, Apple apps), whether an
  old daemon or an old app works against the new broker, how each step is verified and how it is rolled back.
- **Every question answered.** A question still open at the gate blocks it.

## Stage 4: Execute

- Work phase by phase, on a branch, in the lanes the plan names. Run the builds and quick checks for the
  lanes you touched, and no end-to-end test ([ci.md](../engineering/ci.md)): the daily run ticks those items.
- Tick each checklist item with its date and a note in the same commit as the work. The checklists win over the
  status header and the index row, which are updated in that commit too.
- A decision that changes during the build is written into the spec in the same commit, so the next session does
  not plan from a stale page.
- A new question parks the items that depend on it; the rest of the phase continues.
- Docs ship with the change: the pull request that builds a phase updates the pages under `product/` and
  `engineering/` it makes wrong, and `gaps.md` when it opens or closes a gap.

## Stage 5: Release

The deployment checklist has one production action per item, in order. An item starts only after the one before it
is verified and a person has confirmed it. Each item names how it is verified and how it is rolled back. After the
last item, watch what the plan said to watch (broker health, machines reconnecting, the app build reaching
TestFlight) for the window it set, and record the numbers in the item.

A release that carries more than one project also gets a folder under [releases/](../releases/README.md).

## Stage 6: Finish

A project moves to `finished/` when its code has shipped and what remains is rollout or someone else's decision.

1. Write what shipped into `product/` or `engineering/`. Those pages describe the system without linking into the
   project's drafts.
2. Write what is left open into the coding checklist: each item, who owns it, and what unblocks it. A difference
   between the design and the code also goes into [gaps.md](../engineering/gaps.md).
3. `git mv docs/projects/<name> docs/projects/finished/<name>` in one commit with its row in
   [finished/README.md](finished/README.md) and the removal of its row from [projects/README.md](README.md). This is
   the folder's last edit; the pre-commit hook refuses later ones.

### Stale projects

A project with no real commit for 14 days or more, neither shipped nor driven, moves to [stale/](stale/README.md)
with a row naming its state and what would revive it. The folder is not frozen. Reviving it is a `git mv` back to
`docs/projects/<name>/` with its index row restored; finishing it is this stage, run from `stale/`.

## Status header

The first block of every project README:

```markdown
# <Project title>

> Status, <YYYY-MM-DD>: <stage word>. <What is built, released and owed, one or two sentences>.
> Scope: <lanes touched>; <contract change or none>; <migration or none>.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).
```

Stage words, in order: Designing, Designed, Planned, In execution, Built (not released), Live, Finished. One that the
owner decided against is Dropped, whatever stage it was in: its header says when and why, and its row moves to Dropped in
[README.md](README.md#dropped). The pages of `docs/product/` that promised it are changed in the same pull request.

## Templates

### README.md

```markdown
# <Project title>

> Status, <date>: Designing. Scope: <lanes>; <contract change>; <migration>.

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [plan.md](plan.md) | Phases and the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |

## Why

## Findings

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | | `broker/internal/...:10-20` at `<commit>` | |

## What stays

## Design

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | | | | 80%: <basis>; changes if <fact> | | |

## Out of scope
```

### plan.md

```markdown
# <Project title> plan

Spec: [README.md](README.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
[deployment](deployment-checklist.md).

## Constraints

## Spikes

| # | Hypothesis | Disproved if | Setup (machine, versions, commit) | Result | Changed in the design |
| --- | --- | --- | --- | --- | --- |

## Phases

| Phase | Work | Done when |
| --- | --- | --- |
| P1 | | `mise run //broker:check` passes; test items T.1 to T.3 pass |

## Order

## Test design

| Task | Behavior | Test | Suite | Command |
| --- | --- | --- | --- | --- |
| P1.1 | <what a caller observes> | `<TestName>` in `e2e/go/<feature>` | e2e:go | `<command>` |

## Release plan

| Step | What changes | Old daemon or app against it | How it is verified | Rollback |
| --- | --- | --- | --- | --- |
```

### coding-checklist.md

```markdown
# <Project title>: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [ ] G.1 Spec approved by the owner.
- [ ] G.2 Prototype `prototype/<screen>.html` approved by <reviewer> on <date>.
- [ ] G.3 Plan and checklists approved; every question answered.

## P1: <name>

Pull request: <URL>.

- [ ] P1.1 <task>. Tests: T.1, T.2.
- [ ] P1.2 <task>. Tests: none, because <reason>.

## Finish

- [ ] F.1 Current-state pages updated: <paths>.
- [ ] F.2 What is left open is named, and in `gaps.md` where it is a gap.
- [ ] F.3 Moved to `finished/`, row added.
```

### test-checklist.md

```markdown
# <Project title>: test checklist

One test run per item. Authoritative for test state. An end-to-end item is ticked with the daily run that passed it.

- [ ] T.1 P1.1, e2e:go: <behavior>. `<TestName>` in `<file>`, `<command>`. Result: <date, commit>.
- [ ] T.2 P1.1, e2e:web: <behavior>. `<spec>`, `<command>`. Result:
- [ ] T.3 `mise run //<lane>:check` at `<commit>`. Result:
```

### deployment-checklist.md

```markdown
# <Project title>: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it.

- [ ] R.1 Migration `<number>` applied by the new broker on start. After: T.3. Confirmed by: <person, date>.
      Verify: <check>. Rollback: <how>. Result:
- [ ] R.2 Broker `<version>` released. After: R.1. Confirmed by: Verify: Rollback: previous version. Result:
- [ ] R.3 Watch R.2 for <window>: <signals and their normal values>. Stop if: <values>. Result:
```

## Common faults

| Fault | Rule that prevents it |
| --- | --- |
| The index says "Live" while the deployment checklist has the item unticked | The checklists win; the header and index row change in the same commit as the tick |
| A question is still open when the code it decides is written | The plan gate requires every question answered |
| A recommendation is taken as fact | Every recommendation carries a confidence score and its basis |
| The design still offers options a question settled, and the next session plans from it | Decisions are written into the spec in the same commit as the work |
| App code is written against a design nobody reviewed | Each prototype has a gate, and app code waits for it |
| A finished project is the only description of a subsystem | Stage 6 step 1 runs before the move |
| A current-state page links into a project's drafts for a fact | `product/` and `engineering/` state the fact themselves |
| A test written after the code passes on its first run and pins nothing | The test design is written at the plan stage, one row per behavior and per refusal |
| Raw logs with a person's details are committed | Raw evidence lives under the ignored `raw/`; pages hold totals |
