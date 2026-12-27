# tools

The repo's own checks and generators, in Node and shell, one pnpm project (`package.json` here). The root
`mise.toml` runs most of them (`mise run lint`, `structure`, `docs`, `formal`, `affected`, `rename`, `publish:check`, `runner:guard`).

| Folder       | What                                                                                                                                                    |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `affected/`  | Print the lanes a diff touches (`mise run affected`), and pick the Apple tests of a change                                                              |
| `verify/`    | The tests before a push (`mise run verify`, the pre-push hook), their groups (`groups.mjs`) and the Mac and Windows runs still needed (`verify:github`) |
| `daily/`     | Every end-to-end test of `main` once a day (`mise run daily`), its report and its timer                                                                 |
| `lint/`      | Lint and format for every language (`lint.sh`), the comments and colors checks, `golangci.yml`                                                          |
| `structure/` | File and folder size, generated names; `baseline.json` only ever shrinks                                                                                |
| `docs/`      | Docs check (links, headings, Mermaid) and the frozen-folder check of the pre-commit hook                                                                |
| `formal/`    | TLC over the checked models of `docs/engineering/formal` (`mise run formal`), jar pinned                                                                |
| `rename/`    | Apply `product.json` across the repo                                                                                                                    |
| `publish/`   | Checks before going public (`check.sh`, `gitleaks.toml`) and the Actions history cleanup                                                                |
| `runner/`    | The self-hosted runners' pre-job hook that refuses forks' pull requests, and its installer                                                              |
| `release/`   | The changelog and version (`changelog.mjs`), a release (`start.mjs`), TestFlight (`testflight.mjs`), images (`images.sh`)                               |
| `stack/`     | Tests of the broker stack's scripts (`deploy/scripts`, `deploy/backup`), with stand-ins                                                                 |
| `gen-icons/` | Hats, colors, items and places from `design/avatars.json`, old icons from `icons.json`                                                                  |
| `testkit/`   | A throwaway git repo for each test of the scripts above                                                                                                 |

```sh
mise run //tools:install   # pnpm install
mise run //tools:check     # Oxlint, Biome, then the tests
mise run //tools:test      # the tests, on Node's test runner
```

- Each tool ships with its test beside it (`*.test.mjs`), run against a real tree from `testkit/`.
