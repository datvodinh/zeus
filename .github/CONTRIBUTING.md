# Contributing

Thanks for looking. A few rules here differ from most projects, so read these first.

## Before you write code

- Open an issue for anything larger than a small fix, so the design can be agreed before the work.
- [`AGENTS.md`](../AGENTS.md) is the repo map and the rule list, for people and for agents. [`docs/README.md`](../docs/README.md)
  is the index of how the system works.

## The rules that surprise people

- **Tests are end-to-end only** (`e2e/go`, `apps/pwa/e2e`, `e2e/apple`). There are no unit tests. A change ships with the
  end-to-end test that drives it. The one exception is a property test for each fixed bug
  ([`docs/engineering/property-tests.md`](../docs/engineering/property-tests.md)).
- **Docs ship with the change.** Update the page in `docs/` that describes the behavior, and `docs/engineering/gaps.md` when you
  open or close a gap.
- **Wire types change only in `proto/`**, then `mise run gen`. Never edit generated files by hand.
- **Structure is checked**: one main thing per file, at most 500 lines a file and 15 source files a folder
  ([docs/engineering/structure.md](../docs/engineering/structure.md)).
- **Checks run on your machine, not on GitHub.** No workflow runs on a pull request. Run the checks for the lanes you
  touched and say in the pull request what ran ([docs/engineering/ci.md](../docs/engineering/ci.md)).

```sh
mise install          # every pinned tool
mise run affected     # lanes your diff touches
mise run check        # lint, type-check and build
mise run structure && mise run docs
```

## Pull requests

- One purpose per pull request. A contract change (`proto/` or `design/`) updates every platform in the same one.
- No secrets, keys, certificates or personal hosts in the repo, in tests or in fixtures. Fake keys in tests must be
  obviously fake.
- Workflows under `.github/` are changed by the maintainers only.

## License

By contributing you agree that your contribution is licensed under the Apache License 2.0, the license of this
repository ([LICENSE](../LICENSE)). The name, the icon and the Mochi artwork are not open for reuse ([NOTICE](../NOTICE)).
