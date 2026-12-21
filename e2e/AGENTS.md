# e2e

The end-to-end tests: they start the real binaries and drive them the way people and machines do. `README.md` here
says how each suite works. `go/` is the broker and paired daemons with fake harnesses, one package per feature on the
shared `go/stack`. `apple/` holds the XCUITest flows. `compose.yaml` starts Postgres, OpenBao and SeaweedFS (S3) for the
tests; the tests start it themselves. The web suite lives in `apps/pwa/e2e`.

```sh
mise run e2e:go                                  # the Go suite (root task)
cd e2e/go && go test -count=1 ./inbox            # one feature: name its package
mise run e2e:openapi                             # the Go and web suites under the OpenAPI check
mise run perf                                    # the speed tests in go/perf
```

- The Apple suite runs in `apple.yml` on GitHub's macOS runners: a pull request that touches the apps runs the
  classes its change touches (`tools/affected/apple-tests.sh`), a dispatch runs the ones named with `only`, and the
  whole suite runs weekly and with `full` (`docs/engineering/apple-runner.md`). The Mac app's XCUITests (`MacUITests`) are meant for Xcode Cloud, whose workflow has no Test
  action for `AppMac` yet, so they have not run; the Mac is checked by `-f mac_pictures=true`.
- A change that crosses a module boundary ships an end-to-end test here. Before pushing, run the tests of the feature
  you changed.
- GitHub runs `go/` as four parts side by side, dealt by the seconds in `go/parts.txt`
  (`tools/affected/parts.sh`). A new package runs without a line there; give it one when it takes over a minute.
