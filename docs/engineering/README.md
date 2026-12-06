# Engineering

How the repo is built, checked and released, and how we know the system works. Always current, like
[product/](../product/README.md): a change that makes one of these pages wrong updates it in the same pull request.

## Working in the repo

| Page | What it covers |
| --- | --- |
| [development.md](development.md) | Tools, codegen, naming, tests, lint and format, docs, releases, pull requests |
| [openapi.md](openapi.md) | The OpenAPI specs of the broker's plain HTTP, and how every e2e test checks the broker and its clients against them |
| [structure.md](structure.md) | Where code goes in every language, the size limits, where media may live, and the check that enforces them |
| [ci.md](ci.md) | What runs on GitHub (only release and deploy) and which tests to run before you push |
| [apple-runner.md](apple-runner.md) | The self-hosted Mac runner for the Apple workflows |
| [public-release.md](public-release.md) | The public repository: what is published, how the snapshot is made, what stays private |

## How we know it works

| Page | What it covers |
| --- | --- |
| [gaps.md](gaps.md) | Every known difference between the design and the code, in one list |
| [property-tests.md](property-tests.md) | Every fixed bug, its fix and the property test that keeps its rule |
| [performance.md](performance.md) | How fast the paths people wait on are, the speed tests, and the numbers before and after each change |
| [formal/](formal/README.md) | TLA+ models of the run lifecycle, event delivery and subscriptions, checked with TLC |

## Decisions

An ADR records one decision and why it was taken. A decision that changes is a new ADR that names the one it
replaces.

| Page | Decision |
| --- | --- |
| [adr/0001](adr/0001-monorepo-tooling.md) | Native build tools under mise |
| [adr/0002](adr/0002-protobuf-contract.md) | Protobuf with Buf is the only hand-written wire schema |
| [adr/0003](adr/0003-neutral-names.md) | The product name lives only in `product.json` |
| [adr/0004](adr/0004-shared-client-core.md) | One Rust client core for every app |
| [adr/0005](adr/0005-generated-code-and-boundaries.md) | Generated source is committed; boundaries are enforced by tools |
| [adr/0006](adr/0006-structure-rules.md) | Code is grouped by feature and a check keeps it that way |
| [adr/0007](adr/0007-coordinator-on-your-machine.md) | The coordinator and its history run on your machine; the broker is a control plane |
| [adr/0008](adr/0008-openapi-for-plain-http.md) | OpenAPI specifies the broker's plain HTTP, checked by every e2e test |
| [adr/0009](adr/0009-git-is-the-source-of-truth.md) | A project is a git repository; git, S3, Postgres and the vault each hold one kind of state |
