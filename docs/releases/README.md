# Releases

What changed in each version is in [`CHANGELOG.md`](../../CHANGELOG.md), and versions are cut by themselves as
[development.md](../engineering/development.md#releases) says. This folder is the record of rolling one out to a
running broker and its computers: one
dated folder per release, `releases/<YYYY-MM-DD>/`, measured from the last release to the commit on `main` it was
cut from. Each is point in time, like an audit. Its `plan.md` is ticked while the release runs, and
once the release closes the folder is not rewritten; a correction is a new dated folder.

A release folder holds:

| File | Holds |
| --- | --- |
| `README.md` | The version, the commit, a link to its lines in `CHANGELOG.md`, and every merged pull request since the last release |
| `plan.md` | The steps in order (broker, daemon, web app, Apple apps), who confirmed each, and the check after it |
| `migrations.md` | The database migrations it carries and whether the previous broker runs on the new schema; omit it when there are none |

How a release is built and published is in [development.md](../engineering/development.md) and
[ci.md](../engineering/ci.md).

## Index

| Date | Release |
| --- | --- |

None yet.
