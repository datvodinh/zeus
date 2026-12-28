# e2e

The end-to-end tests: they start the real binaries and drive them the way people and machines do. `README.md` here
says how each suite works. `go/` is the broker and paired daemons with fake harnesses, one package per feature on the
shared `go/stack`. `apple/` holds the XCUITest flows. `compose.yaml` starts Postgres, OpenBao and SeaweedFS (S3) for the
tests; the tests start it themselves. The web suite lives in `apps/pwa/e2e`.

**Never run any of these for a change**, not a suite and not a single test, here, in a simulator or on GitHub: everything
runs once a day on `main` (`docs/engineering/ci.md`, The daily run). That holds for a test you write or fix too; the next
daily run shows whether it passes. These commands are for that run, and for when the owner asks:

```sh
mise run e2e:go                                  # the Go suite (root task)
cd e2e/go && go test -count=1 ./inbox            # one feature: name its package
mise run e2e:openapi                             # the Go and web suites under the OpenAPI check
mise run perf                                    # the speed tests in go/perf
mise run e2e:real                                # the agents' own programs, on your sign-ins: go/real
```

- The Apple suite runs in `apple.yml` on GitHub's macOS runners, started by the daily run (`docs/engineering/apple-runner.md`). The Mac app's XCUITests (`MacUITests`) are meant for Xcode Cloud, whose workflow has no Test
  action for `AppMac` yet, so they have not run.
- A change that crosses a module boundary ships an end-to-end test here, written and not run.
- `go/` and the web suite run on the computer that has the daily run, never on GitHub.
