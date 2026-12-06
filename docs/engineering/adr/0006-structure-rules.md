# 0006. Code is grouped by feature and a check keeps it that way

Status: accepted, 2026-11-28

## Decision
Inside every top folder, code is grouped by feature with the same feature names in every language, one main thing per
file. A hand-written source file is at most 500 lines and a folder holds at most 15 source files. Generated code is
in a `gen/` folder or has `.gen.` in its name. `docs/engineering/structure.md` holds the rules and the layout of each area.

`mise run structure` (`tools/structure/check.mjs`) checks the limits, placeholder packages, generated names and the
list of top-level folders. What was over the limits on the day the rules arrived is in `tools/structure/baseline.json`,
which can only shrink. The check runs in `mise run check` and in a pre-push hook, because pull requests run no
checks on GitHub (docs/engineering/ci.md). Import direction stays with each language's own tool (ADR 0005): depguard, Biome, the
Swift package manifest.

## Why
The top-level layout was sound, but each area had grown as a few very large files in one folder: one broker package
with every handler on one type, one Swift file per feature of up to 1,159 lines, a flat web app. Most code here is
written by agents, which add to the file they are already in unless something refuses. Review did not hold the
shape, so a tool does.

## Consequences
A change to a file on the baseline cannot make it longer: the new code goes into a new file in the right folder. Each
area is moved to its target layout in its own pull requests (the status table in `docs/engineering/structure.md`). A new
top-level folder needs an ADR and a line in the check.
