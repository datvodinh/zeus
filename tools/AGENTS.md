# tools

The repo's own checks and generators, in Node and shell, one pnpm project (`package.json` here). The root
`mise.toml` runs most of them (`mise run lint`, `structure`, `docs`, `formal`, `affected`, `rename`, `publish:check`, `runner:guard`).

| Folder            | What                                                                                           |
| ----------------- | ---------------------------------------------------------------------------------------------- |
| `affected/`       | Print the lanes a diff touches (CI and `mise run affected`)                                    |
| `lint/`           | Lint and format for every language (`lint.sh`), the comments and colors checks, `golangci.yml` |
| `structure/`      | File and folder size, generated names; `baseline.json` only ever shrinks                       |
| `docs/`           | Docs check (links, headings, Mermaid) and the frozen-folder check of the pre-commit hook       |
| `formal/`         | TLC over the checked models of `docs/engineering/formal` (`mise run formal`), jar pinned       |
| `rename/`         | Apply `product.json` across the repo                                                           |
| `publish/`        | Checks before going public (`check.sh`, `gitleaks.toml`) and the Actions history cleanup       |
| `runner/`         | The self-hosted runners' pre-job hook that refuses forks' pull requests, and its installer     |
| `release/`        | The stack's images (`images.sh`, `mise run images`); tests of `apps/apple/mac-release.sh`      |
| `stack/`          | Tests of the broker stack's scripts (`deploy/scripts`, `deploy/backup`), with stand-ins        |
| `gen-components/` | Component contracts from `design/components.json`                                              |
| `gen-icons/`      | Project icon maps from `design/icons.json`                                                     |
| `testkit/`        | A throwaway git repo for each test of the scripts above                                        |

```sh
mise run //tools:install   # pnpm install
mise run //tools:check     # Oxlint, Biome, then the tests
mise run //tools:test      # the tests, on Node's test runner
```

- Each tool ships with its test beside it (`*.test.mjs`), run against a real tree from `testkit/`.
