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
