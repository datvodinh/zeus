# Public release

The code is published as a second, public repository made from a snapshot of `main`. The repository the work
happens in stays private. This page says why, what the snapshot changes, and what must never move to the public
side. The public repository does not exist yet: creating it is the owner's step.

## Why a snapshot and not a visibility switch

Making a private repository public also publishes things that are not code:

- **The Mac runner.** While the repository is private the Apple workflows run on a self-hosted runner on a personal
  Mac ([apple-runner.md](apple-runner.md)). On a public repository a pull request from a fork can add its own
  workflow with the runner's labels and run it there. So a public repository never has that runner: the Apple jobs
  pick GitHub's own Mac runners there, and the self-hosted runners must be removed in Settings, Actions, Runners
  before a repository that has them is made public.
- **Actions history.** Every past run's logs and artifacts become readable by everyone.
- **Commit history.** Author mail addresses, private session links in commit messages and files that were removed
  long ago all stay in history.

A snapshot has none of these: one commit, one public author, no runs.

## If this repository is made public instead

It can be, once three things are done, in this order:

1. Remove both self-hosted runners (Settings, Actions, Runners). The workflows already pick GitHub's runners in a
   public repository, but a registered runner would still take a job that a fork's pull request aims at its labels.
2. Delete the Actions history. `tools/publish/clean-actions.sh` (`mise run publish:clean-actions`) lists every
   workflow run, artifact and cache; with `--delete` it removes them and fails unless none are left. Deleting cannot
   be undone, and Xcode Cloud's builds are not touched (they live at Apple).
3. Accept what stays: the commit history with its author addresses and old files, and every pull request.

## What is published

`tools/publish/snapshot.sh` (`mise run publish:snapshot <new-folder>`) writes the tree of a commit into a new folder
as one commit. It never pushes.

| Step | What it does |
| --- | --- |
| Export | `git archive` of the commit: tracked files only, no history |
| Owner-only values | The default broker host in `apps/apple/Project.swift` becomes empty (builds set `TUIST_BROKER_HOSTS`); the contract's notes on who decided what say "the owner" |
| Refusal checks | Stops if the tree holds a tailnet host, a real home folder path, a personal mail address, a private session link, a private key, no `LICENSE`, or anything gitleaks reports (`.gitleaks.toml`) |
| Commit | One commit, "Initial public release", authored and committed with the GitHub noreply address you pass in |

```sh
PUBLIC_AUTHOR_NAME="Your Name" PUBLIC_AUTHOR_EMAIL="ID+login@users.noreply.github.com" \
  mise run publish:snapshot ../public
```

## What stays private

- The self-hosted runners. The public repository gets no self-hosted runner: its Apple jobs run on GitHub's own.
- Apple signing secrets, unless the owner adds them to the public repository so `testflight.yml` can upload from
  there. The workflows are dispatch-only, so only people with write access can start a job that reads them.
- This repository's branches, pull requests, Actions runs and history.

## Settings for the public repository

Set these when it is created, before the first push:

- Actions: require approval for all external contributors; workflow token read-only by default.
- A ruleset on `main`: pull requests required, no force pushes, review from code owners (`.github/CODEOWNERS`).
- Secret scanning with push protection, Dependabot alerts, private vulnerability reporting ([SECURITY.md](../SECURITY.md)).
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
- Broker-held subscription sign-in ([agents.md](agents.md)) is subject to each provider's terms for third-party
  tools. Decide whether the public build keeps it on by default.
