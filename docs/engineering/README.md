# Engineering

How the repo is built, checked and released, and how we know the system works. Always current, like
[product/](../product/README.md): a change that makes one of these pages wrong updates it in the same pull request.

## Working in the repo

| Page | What it covers |
| --- | --- |
| [development.md](development.md) | Tools, codegen, naming, tests, lint and format, docs, releases, pull requests |
| [openapi.md](openapi.md) | The OpenAPI specs of the broker's plain HTTP, and how every e2e test checks the broker and its clients against them |
| [structure.md](structure.md) | Where code goes in every language, the size limits, where media may live, and the check that enforces them |
| [testing.md](testing.md) | The test layers (unit, property, integration, end-to-end), the rules and each module's tools |
| [ci.md](ci.md) | The tests before a push: the hooks, the lanes and what each one runs; and what is left for GitHub, started on purpose |
| [apple-runner.md](apple-runner.md) | The Apple workflows on GitHub's macOS runners: what a run does, inputs, signing |
| [public-release.md](public-release.md) | Making this repository public: what it publishes, the checks and settings first, the runners' fork guard |

## How we know it works

| Page | What it covers |
| --- | --- |
| [gaps.md](gaps.md) | Every known difference between the design and the code, in one list |
| [property-tests.md](property-tests.md) | Every fixed bug, its fix and the property test that keeps its rule |
| [performance.md](performance.md) | How fast the paths people wait on are, the speed tests, and the numbers before and after each change |
| [formal/](formal/README.md) | TLA+ models of the run lifecycle, event delivery and subscriptions, checked with TLC |
