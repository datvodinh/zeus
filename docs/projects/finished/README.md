# Finished projects

Projects whose work is **built, merged and no longer driven**. They live here so that [projects/](../README.md) reads
as the list of what is being worked on now. Each folder is the record of what shipped, what changed from the plan and
what was left open.

A finished project is frozen. Moving it in is its last edit, and the pre-commit hook refuses later ones
(`tools/docs/frozen.mjs`). To work on it again, move the folder back out to `docs/projects/<name>/`. The description
of the running system is in [product/](../../product/README.md) and [engineering/](../../engineering/README.md),
never here.

| Project | What shipped | Moved here | Left open |
| --- | --- | --- | --- |
| [docs-match-code](docs-match-code/README.md) | `product/` and `engineering/` say what the code does at `ddc0d841`: 13 gaps.md rows, 20 product and 10 engineering findings fixed; every wire request named in `protocol.md`, checked by `mise run docs`; every mise task in its folder's AGENTS.md | 2026-12-10 | The product choices behind three findings: the web's narrow tab bar ([web-catches-up](../web-catches-up/README.md) D1), the iPad's layout ([apple-apps-finish](../apple-apps-finish/README.md) D1), web Settings (web-catches-up D3) |

None yet.
