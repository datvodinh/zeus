# Contributing

Thanks for looking. A few rules here differ from most projects, so read these first.

## Before you write code

- Open an issue for anything larger than a small fix, so the design can be agreed before the work.
- [`AGENTS.md`](../AGENTS.md) is the repo map and the rule list, for people and for agents. [`docs/README.md`](../docs/README.md)
  is the index of how the system works.

## The rules that surprise people

- **A change ships with its tests**: unit tests beside the code, an integration test where packages meet, an
  end-to-end test (`e2e/go`, `apps/pwa/e2e`, `e2e/apple`) where it crosses a module boundary, and a property test for
  each fixed bug ([`docs/engineering/testing.md`](../docs/engineering/testing.md)).
- **A change file ships with the change.** What a person using an app or running a broker would notice adds one
  small file to [`changes/`](../changes/README.md); the next release turns it into [`CHANGELOG.md`](../CHANGELOG.md)
  ([Releases](../docs/engineering/development.md#releases)).
- **Docs ship with the change.** Fix every doc the change makes wrong in the same pull request: the page in `docs/`
  that describes the behavior, `docs/engineering/gaps.md` when you open or close a gap, and any README or AGENTS.md
  that names what changed.
- **Wire types change only in `proto/`**, then `mise run gen`. Never edit generated files by hand.
- **Structure is checked**: one main thing per file, at most 500 lines a file and 15 source files a folder
  ([docs/engineering/structure.md](../docs/engineering/structure.md)).
- **The tests run on your machine, not on GitHub.** `mise run verify` runs the ones your change needs, and the pre-push
  hook refuses a push until they pass ([docs/engineering/ci.md](../docs/engineering/ci.md)). Say in the pull request
  what ran and what you saw when you used the change. The end-to-end tests run once a day, on `main`, and never for a
  change: write the one your change needs, and do not run it.

```sh
mise install            # every pinned tool, and the git hooks
mise run verify --list  # the lanes your change touches
mise run verify         # their builds, lint, unit and database tests (needs Docker)
```

## Pull requests

- One purpose per pull request. A contract change (`proto/` or `design/`) updates every platform in the same one.
- No secrets, keys, certificates or personal hosts in the repo, in tests or in fixtures. Fake keys in tests must be
  obviously fake.
- Workflows under `.github/` are changed by the maintainers only.

## License

By contributing you agree that your contribution is licensed under the Apache License 2.0, the license of this
repository ([LICENSE](../LICENSE)). The name, the icon and the Mochi artwork are not open for reuse ([NOTICE](../NOTICE)).
