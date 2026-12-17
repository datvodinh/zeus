# Audits

The system as it was on one date. An audit is never edited after it lands, not for a typo, not for a moved link. A
correction is a new dated audit that names the one it corrects. Measurements, benchmark runs, investigations, spikes
and reviews are audits too. An audit made inside a project stays in that project's folder.

## Rules

- **One file per audit**, named `<topic>_<YYYY-MM-DD>.md` in snake case, the date being the day the facts were
  gathered.
- **It says how it was gathered**: the commit, the machine, the versions and the commands, so a later reader can tell
  what has changed since.
- **It changes nothing else.** What an audit finds is fixed in code, written into `product/` or `engineering/`, added
  to [gaps.md](../engineering/gaps.md), or turned into a [project](../projects/README.md). Those pages state the fact
  themselves and may link here for the evidence.
- **Add a row below** in the same commit. The pre-commit hook refuses an edit, a rename or a removal of an existing
  audit (`tools/docs/frozen.mjs`); this index is the one file here that changes.

## Index

| Date | Audit | What it records |
| --- | --- | --- |
| 2026-11-23 | [harness_cli_output_2026-11-23](harness_cli_output_2026-11-23.md) | What each harness CLI actually emits, recorded before the adapters were written. Moved here from `docs/spikes/week0.md` on 2026-12-06 |
| 2026-12-06 | [git_source_of_truth_2026-12-06](git_source_of_truth_2026-12-06.md) | ADR 0009 checked rule by rule against the code and a live install: none of it is built, where each kind of state is today, and six differences the gaps list did not have |
| 2026-12-07 | [openbot_worker_overview_2026-12-07](openbot_worker_overview_2026-12-07.md) | Our worker compared with OpenBot's at the worker level only: scope, method, summary, and the five parts below |
| 2026-12-07 | [openbot_worker_harnesses_2026-12-07](openbot_worker_harnesses_2026-12-07.md) | How each side starts and talks to agent CLIs: transports, sessions, stalls, steering, effort, subagents |
| 2026-12-07 | [openbot_worker_tools_2026-12-07](openbot_worker_tools_2026-12-07.md) | The tools each side gives agents and how they reach each CLI; outside MCP servers; questions; permission requests |
| 2026-12-07 | [openbot_worker_isolation_2026-12-07](openbot_worker_isolation_2026-12-07.md) | Files, network, OS user, environment, agent homes, sign-ins and keys, local attack surface |
| 2026-12-07 | [openbot_worker_screens_2026-12-07](openbot_worker_screens_2026-12-07.md) | Computer use, watching and driving from another device, browser control |
| 2026-12-07 | [openbot_worker_runtime_2026-12-07](openbot_worker_runtime_2026-12-07.md) | The host process: connecting, crash recovery, updates, state, moving work, machine reporting |
| 2026-12-17 | [tests_2026-12-17](tests_2026-12-17.md) | What every unit and integration test runs beside the end-to-end flows, the rule that removed 2,077 of 6,258 tests with no line left unrun, and what was kept whatever it runs |
