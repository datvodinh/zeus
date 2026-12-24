# Public release

This repository is public, in place: the same repository, its history, its issues and its pull requests, since
2026-12-14. This page says what that publishes, what was checked and set first, and the order of the steps, to repeat
for a repository made public the same way. Nothing here changes a visibility or deletes on its own.

## What a public repository publishes

| What | Published as it is | What is done about it |
| --- | --- | --- |
| The tree | Every tracked file on every branch | `mise run publish:check` refuses a tailnet host, a real home folder, a personal mail address, a private session link or anything gitleaks finds |
| The history | Every commit GitHub holds: branches and every pull request's head, closed ones too | The check scans all of it with gitleaks, from a fresh mirror of GitHub |
| Who wrote it | Each commit's author and committer name and address | The check lists the addresses. Keeping them is the owner's choice: hiding them means rewriting every commit (below) |
| Actions | Every run's logs, artifacts and caches | `mise run publish:clean-actions` lists them; `-- --delete` removes them |
| The self-hosted runners | A fork's pull request can aim a workflow at their labels | None is registered since 2026-12-14; one registered again gets the fork guard first ([ci.md](ci.md#self-hosted-runners-and-forks)) |
| Pull requests, issues, reviews | Their text, comments and commit lists | Nothing: read them as public before the switch |

## The checks

`tools/publish/check.sh` (`mise run publish:check`) changes nothing. It checks the tracked files with its own
patterns and gitleaks (`tools/publish/gitleaks.toml`, the version `mise.toml` pins; without gitleaks it refuses and
says to run `mise install`), then clones a mirror of GitHub's copy, which brings every branch and every pull request's
head, and scans every commit with gitleaks. It ends with the author and committer addresses in that history. It fails
on any finding; `--history <git folder>` scans a local repository instead of a fresh mirror.

The made-up keys of the tests are allowed in `gitleaks.toml` by their exact shape, never by path or by turning a rule
off, so a real key added to a test still fails. On 2026-12-14 the check passed: 1,241 commits on 467 refs, no secret,
and the tree free of personal values once the default broker host left `apps/apple/Project.swift` (it lives in the
history, in two commits).

`tools/publish/clean-actions.sh` lists every workflow run, artifact and cache; with `--delete` it removes them and
fails unless none are left. It refuses while a run is still going. Deleting cannot be undone, and Xcode Cloud's builds
are not touched (they live at Apple).

## The commit history

The history carries the mail addresses of everyone who committed. To publish without them, every commit is rewritten
with each person's GitHub noreply address (`<id>+<login>@users.noreply.github.com`) using `git filter-repo
--mailmap`, and every branch is force-pushed. That changes every commit id: open pull requests and every checkout and
worktree must be rebuilt from the new history, the pull requests GitHub already holds keep the old commits (their
refs cannot be rewritten), and the allowlist above still holds because it matches shapes, not commits. Rewrite another
person's address only with their consent. This repository was published with its history as it was.

## Settings

All set on 2026-12-14, right after the switch:

- Actions, fork pull request workflows: require approval for all external contributors. GitHub offers this only on
  public repositories, so set it right after the switch:
  `gh api -X PUT repos/OWNER/REPO/actions/permissions/fork-pr-contributor-approval -f approval_policy=all_external_contributors`.
  The runners' guard does not depend on it: approval only decides whether GitHub's own runners run a fork's job.
  Approving one still means reading its `.github/workflows/` changes first: on GitHub's runners it gets a read-only
  token and no secrets.
- Workflow token read-only by default (already so). The `cut` job of `release.yml` asks for `contents: write` to
  push each release's commit and tag to `main`; it runs only on `main`, when someone with write access starts it. "Allow GitHub Actions to create and approve pull requests" is on,
  and no workflow uses it.
- A ruleset on the default branch, "main: no force push or deletion".
- Secret scanning with push protection, Dependabot alerts, private vulnerability reporting
  ([SECURITY.md](../../.github/SECURITY.md)). Wiki off.

## In order

1. No self-hosted runner, or the fork guard on every one ([ci.md](ci.md#self-hosted-runners-and-forks)).
2. `mise run publish:check` passes at `main`.
3. The owner decides about the history's addresses, and rewrites it first if so (above).
4. `mise run publish:clean-actions -- --delete` once no run is going, then the switch:
   `gh repo edit OWNER/REPO --visibility public --accept-visibility-change-consequences`.
5. The fork approval setting, then the ruleset and the security settings above.

## License and names

The code is under the Apache License 2.0 (`LICENSE`). The product name, the icon and the Mochi artwork are not part
of that grant (`NOTICE`). The name, bundle identifier prefix and registry are settings in `product.json`
(`mise run rename`), so the public name can change without touching code. The bundle identifier prefix stays the one
the App Store and TestFlight apps are registered under: changing it makes new apps there.

## Not done yet

- The Go module path (`goModule`) and `registry` in `product.json` are still placeholders. Set them to this
  repository's address before others import the module: a module path is hard to change after that.
- The recorded harness streams in `proto/testdata` come from a real session and list the tools it had. Record them
  again from a clean profile if that list should not be public.
