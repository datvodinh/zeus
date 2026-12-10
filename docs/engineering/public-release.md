# Public release

The code is published as a second, public repository made from a snapshot of `main`. The repository the work
happens in stays private. This page says why, what the snapshot changes, and what must never move to the public
side. The public repository does not exist yet: creating it is the owner's step.

## Why a snapshot and not a visibility switch

Making a private repository public also publishes things that are not code:

- **The Mac runner.** The Apple workflows run on a self-hosted runner on a personal Mac
  ([apple-runner.md](apple-runner.md)). On a public repository a pull request from a fork can add its own workflow
  with the runner's labels and run it there. The runner stays on the private repository.
- **Actions history.** Every past run's logs and artifacts become readable by everyone.
- **Commit history.** Author mail addresses, private session links in commit messages and files that were removed
  long ago all stay in history.

A snapshot has none of these: one commit, one public author, no runs.

## What is published

`tools/publish/snapshot.sh` (`mise run publish:snapshot <new-folder>`) writes the tree of a commit into a new folder
as one commit. It never pushes.

| Step | What it does |
| --- | --- |
| Export | `git archive` of the commit: tracked files only, no history |
| Owner-only values | The default broker host in `apps/apple/Project.swift` becomes empty (builds set `TUIST_BROKER_HOSTS`); the contract's notes on who decided what say "the owner" |
| Refusal checks | Stops if the tree holds a tailnet host, a real home folder path, a personal mail address, a private session link, a private key, no `LICENSE`, or anything gitleaks reports (`tools/publish/gitleaks.toml`) |
| Commit | One commit, "Initial public release", authored and committed with the GitHub noreply address you pass in |

```sh
PUBLIC_AUTHOR_NAME="Your Name" PUBLIC_AUTHOR_EMAIL="ID+login@users.noreply.github.com" \
  mise run publish:snapshot ../public
```

## What stays private

- The self-hosted runners and every Apple signing secret. The public repository gets no runner and no secrets.
- `apple.yml`, `testflight.yml` and the `apple` job of `release.yml` are published as files but can only run where a
  runner with their labels exists, which is the private repository.
- This repository's branches, pull requests, Actions runs and history.

## Settings for the public repository

Set these when it is created, before the first push:

- Actions: require approval for all external contributors; workflow token read-only by default.
- A ruleset on `main`: pull requests required, no force pushes, review from code owners (`.github/CODEOWNERS`).
- Secret scanning with push protection, Dependabot alerts, private vulnerability reporting ([SECURITY.md](../../.github/SECURITY.md)).
- Wiki off.

## License and names

The code is under the Apache License 2.0 (`LICENSE`). The product name, the icon and the Mochi artwork are not part
of that grant (`NOTICE`). The name, bundle identifier prefix and registry are settings in `product.json`
(`mise run rename`), so the public name can change without touching code.

## Not done yet

- The Go module path (`goModule`) and `registry` in `product.json` are still placeholders. Set them once the public
  repository's address is known: a module path is hard to change after others import it.
- The recorded harness streams in `proto/testdata` come from a real session and list the tools it had. Record them
  again from a clean profile before publishing.
- Broker-held subscription sign-in ([infrastructure/harnesses.md](../product/infrastructure/harnesses.md)) is subject to each provider's terms for third-party
  tools. Decide whether the public build keeps it on by default.
