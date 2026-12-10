# Git host adapter

> Status, 2026-12-10: Designing. Findings and the design written; 8 questions wait for the owner; nothing built.
> Scope: shared (`seam`), project (`forge`, `state`), broker (`pkg/github`, a new `pkg/gitlab`, wiring), the apps'
> link parsing; a contract change (repository host, commit links, the credential kind); one migration (the
> credential kind).
> Plan: not written yet.

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |

## Why

Git is the single source of truth for a project: its work, its durable state in `.zeus/`, and its agents' memory.
The service that hosts the repository is not. The product goes to market in two phases, open source first and then
the strongest use case sold to enterprises ([model.md](../../product/model.md#where-it-is-going)), and enterprises
choose their git host and often run their own. A product that only speaks GitHub cannot be sold to a GitLab shop.

So the git host becomes an adapter: one host-neutral interface the rest of the code uses, with a GitHub
implementation (what exists today, moved behind it) and a GitLab one. The rule is in
[infrastructure/README.md](../../product/infrastructure/README.md#git-is-the-record-the-git-host-is-an-adapter) and the gap in
[gaps.md](../../engineering/gaps.md#git-as-the-source-of-truth-2026-12-06).

This project does not change what git is used for. That is
[git-source-of-truth](../git-source-of-truth/README.md); this project changes where the repository may live.

## Findings

Evidence at `ae8a8f82`.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| H1 | A seam exists, and its repository half is already nearly host-neutral: open, read, merge and close a pull request, its files and checks, branches, read and commit files on a branch | `shared/seam/github.go:38-73` (`seam.Repo`) | Most of the interface stays; it is renamed and its errors change |
| H2 | The other half is GitHub App-shaped: `App()` returns GitHub's web and git host, `AppToken` and `ChecksToken` are installation tokens | `shared/seam/github.go:11-27` | Token issue has to become a host-neutral call with an access level |
| H3 | Forge decides what happened from GitHub's HTTP status: 405 is a merge conflict, 409 a moved head, 403/405/422 a blocked merge, 404 not found, 403/422 on checks a missing permission | `project/forge/integration.go:161-162`, `pages.go:170-177`, `pulls.go:143-149`, `pulls.go:184-189` | GitLab answers differently (406 for a conflict, 405 for a draft or a pending pipeline, and reported to mix them up). Moving to GitLab with these checks would misread every refusal |
| H4 | The status crosses the project/broker seam as a number too | `shared/seam/remote/remote.go:107-124` | The remote seam carries typed errors instead |
| H5 | A repository is `owner/name`, exactly one slash | `project/forge/forge.go:96-103` (`repoName`), `mentions.go:20-21` (`prLink`), `apps/pwa/app/src/lib/git.ts:42-53` | GitLab paths have subgroups (`group/sub/name`) and are refused today |
| H6 | Links are built as GitHub's: `/pull/N` is the only pull request address parsed, `https://github.com` is the fallback web host, and the apps make commit links on `github.com` themselves | `project/forge/mentions.go:21,29,81`; `apps/pwa/app/src/lib/git.ts:42,55`; `apps/apple/App/Sources/Features/Git/Names.swift:24,52` | A GitLab merge request (`/-/merge_requests/N`) or commit (`/-/commit/sha`) is not recognized, and commit links point at the wrong host |
| H7 | Without the App, forge falls back to the workspace's own `github_token` credential, and asks "connect GitHub" | `project/forge/forge.go:118-121`; `proto/protocol/v1/logins.proto:65` | The credential kind names one host |
| H8 | The App is the broker's; a second workspace gets a token only for a repository its own GitHub connection can push to (`Gate`) | `broker/pkg/github/gate.go:13-60` | The rule is right for every host; it sits inside the GitHub package |
| H9 | The daemon's side is already host-neutral: the git credential helper asks for host, protocol and path, and gets a username and a token | `project/forge/forge.go:124-157`; `proto/protocol/v1/logins.proto:182-188` | Workers need no change beyond the username each host expects (`x-access-token` on GitHub) |
| H10 | Pull requests are polled, not pushed by webhooks | `broker/cmd/broker/main.go:66-67` (`-pull-poll`, `-pull-idle`) | No webhook receiver to port |
| H11 | `.zeus/` is committed with GitHub's Git Data API, so it works wherever the project side runs, with no clone | `docs/product/architecture.md`, Storage; `seam.Repo.Commit` | Needs a GitLab equivalent; GitLab's Commits API takes several file actions in one commit |
| H12 | GitLab has no counterpart to an installation token. A project access token expires on a date (the next day at the soonest), can be revoked by API, and lasts at most a year; a CI job token exists only inside a pipeline | GitLab's [project access tokens API](https://docs.gitlab.com/ee/api/project_access_tokens.html), [token TTL issue](https://gitlab.com/gitlab-org/gitlab/-/issues/335535); not yet tried here | Short-lived tokens on GitLab are minted and revoked by the broker, not expired by the host (Design, Tokens) |
| H13 | Words on the wire and in the database say GitHub: `PullRequest` "as GitHub last said", checks `unknown` "GitHub did not let the broker read them", `Project.repository` "the project's one GitHub repository", `-pull-poll` "ask GitHub" | `proto/protocol/v1/git.proto:9,20,32`; `common.proto:82`; `shared/db/migrations/00023_pull_requests.sql:2` | Comments and help text change; the shapes mostly do not |

## What stays

- The pull request flow: threads open pull requests into the integration branch, the coordinator merges there, only
  a person merges into the default branch.
- Polling for pull request state, and its paces.
- The daemon's git credential helper and its protocol.
- The state writer's design: a commit on the integration branch by the control side, forward only, waiting while
  the host is away. It goes through the adapter instead of GitHub.
- "Continue with GitHub" sign-in. Signing in is identity, not the git host (question D7).
- The word "pull request" in the product, unless D6 says otherwise.

## Design

### Two paths to a repository

```mermaid
flowchart LR
  subgraph worker [A worker]
    agent[Agent run] -->|git clone, fetch, push| helper[git credential helper]
  end
  subgraph project [The project side]
    forge[forge] --> host[githost.Host]
    state[state writer] --> host
  end
  subgraph broker [The broker]
    gh[GitHub adapter]
    gl[GitLab adapter]
  end
  helper -->|short-lived token| forge
  host --> gh
  host --> gl
  gh --> github[(GitHub or GitHub Enterprise)]
  gl --> gitlab[(GitLab.com or self-managed)]
  agent -.->|git over HTTPS| github
  agent -.->|git over HTTPS| gitlab
```

- **On a worker, git.** Clone, branch, commit and push run as git against the remote, with a token from the
  credential helper. Nothing there knows the host's API.
- **On the control side, the adapter.** What needs the host's API (tokens, pull requests, checks, making a
  repository, reading or committing a file without a clone, links) goes through one interface. Only the adapters
  import a host's client or know its status codes.

### The interface

`shared/seam/githost.go` replaces `shared/seam/github.go`. Sketch, not final:

```go
// Host is one git host the broker is set up for.
type Host interface {
    Kind() string                // "github" or "gitlab"
    Name() string                // its git host, "github.com", "gitlab.example.com"
    Token(ctx context.Context, repos []string, access Access) (Token, error)
    Revoke(ctx context.Context, t Token) error
    On(repo string, t Token) Repo
    Repositories(ctx context.Context) (repos []RepoInfo, namespaces []string, err error)
    MakeRepository(ctx context.Context, namespace, name string) error
    Links() Links
}

type Access int // Write: contents and pull requests; ReadChecks: checks and statuses only

type Links interface {
    Repo(repo string) string
    Pull(repo string, n int) string
    Commit(repo, sha string) string
    Remote(repo string) string            // https clone URL
    ParsePull(url string) (repo string, n int, ok bool)
    ParseCommit(url string) (repo, sha string, ok bool)
}
```

`Repo` keeps the methods of today's `seam.Repo` (H1). A GitLab merge request is a `Pull`; its `iid` is the number.

### Errors are typed

The adapter turns every refusal into one of a closed set, and nothing outside it reads a status:

| Error | GitHub | GitLab |
| --- | --- | --- |
| `ErrNotFound` | 404 | 404 |
| `ErrConflict`: cannot merge for conflicts | 405 with a conflict message | 406, or 405 with `has_conflicts` when it is re-read |
| `ErrHeadMoved` | 409 | 409 (`sha` mismatch) |
| `ErrBlocked{Reason}`: protected, draft, checks pending or failed | 403, 405, 422 | 405, 401/403 on a protected branch |
| `ErrDenied`: the token lacks the permission | 403/422 on checks | 403 |
| `ErrMoved`: a commit lost the race | 422 on the ref update | 400 with "has been modified" on a commit |
| `ErrRepositoryExists` | 422 | 400 "has already been taken" |
| `ErrUnavailable` | 5xx, network | 5xx, network |

Because GitLab is reported to confuse 405 and 406 (H3), its adapter re-reads the merge request after a refused merge
and decides from `has_conflicts`, `draft`, `detailed_merge_status`, not from the status. The remote seam carries the
error's name, not a number (H4).

### Repository identity

A project's repository is a **host** and a **path**. The path has one or more namespaces before the name
(`acme/api`, `acme/platform/api`). `repoName`, the `pr:` and `commit:` link forms and the apps' parsing accept
several segments. How the host is carried on the wire is D2.

### Tokens

| | GitHub | GitLab |
| --- | --- | --- |
| What the broker holds | The App's private key (today) | A group access token for a bot member, Maintainer, in the vault (D3) |
| Token for a run's write | Installation token for the task's repositories, about an hour | A project access token per repository, `write_repository` and `api`, expiring the next day, **revoked by the broker when the run ends** or its lease expires |
| Token for checks | Installation token with checks and statuses read only | A project access token with `read_api`, cached a day and revoked at expiry |
| Username for git | `x-access-token` | The token's bot user name |
| Fallback with nothing set up | The workspace's own token (`github_token` today) | The workspace's own personal token |

GitLab tokens cannot be made to expire in an hour (H12). The broker makes up for it: it records every token it
mints as a lease, revokes it when the run ends, and a sweep revokes any it missed. Every mint and revoke is audited
with the host, the repository and the run.

### The workspace gate, for every host

`Gate` (H8) moves above the adapters: a workspace that is not the operator's gets a token from the broker's
credential only for a repository its own connection to that host can push to, proved for ten minutes. Same rule,
any host.

### Links reach the apps whole

The broker turns every name of a pull request or commit into a full URL with the adapter's `Links` before the apps
see it, as `mentions.go` already does for `pr:`. The apps stop building `github.com` addresses (H6) and recognize a
pull request or commit by the `pr:` and `commit:` forms only.

### Checks

GitHub: check runs and commit statuses (today). GitLab: the commit's latest pipeline and its external statuses.
Both map onto `passed | failed | running | none | unknown`.

### Configuration

GitHub keeps `BROKER_GITHUB_*`. GitLab adds `BROKER_GITLAB_URL` (default `https://gitlab.com`) and its token, read
from OpenBao or a file like the App key. `mise run doctor` checks each host it is set up for: it reaches the API,
and the credential has the scopes it needs.

### Testing

One contract suite every adapter passes, run against a fake of each host that speaks its HTTP API (the fake GitHub
exists in `e2e/go`; a fake GitLab is new). The forge and state tests run once per adapter. An optional canary runs
the suite against real GitHub and GitLab.com when their tokens are set.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | Which hosts in this project? | GitHub only behind the adapter; GitHub and GitLab; also Gitea/Forgejo or Bitbucket | GitHub and GitLab, both cloud and self-managed. A second real adapter is what proves the interface; others later | 80%: GitLab is the common enterprise alternative; changes if a first customer uses another | | |
| D2 | How does a project name its host? | A `repository_host` field beside `repository`, empty meaning the broker's default host; or one string `host/path` | A separate field. Old projects and every `pr:owner/name#N` key stay as they are | 65%: smaller migration; changes if one workspace must use two hosts often, where one string is simpler | | |
| D3 | GitLab: what does the broker hold? | A group access token for a bot; an OAuth application acting as a user; personal tokens only | A group access token, minting and revoking project tokens per run | 55%: matches the App's shape and least privilege; **needs a spike**: whether a group token may mint project tokens, and whether GitLab.com needs Premium for them | | |
| D4 | Can one workspace use several hosts at once? | One host a workspace; several, chosen per project | One host a broker in the first build; the interface allows several | 60%: a team usually has one host; changes if an enterprise migrating between hosts is a target | | |
| D5 | The state writer on GitLab: API commit or git? | GitLab's Commits API through the adapter; a commit from the coordinator's clone | The API, through the adapter: the same design as GitHub, and no clone needed | 75%: GitLab's API takes several file actions in one commit; changes if its reported 100-file limit or a lack of atomicity bites | | |
| D6 | What does the app call it on GitLab? | "Pull request" everywhere; "merge request" on a GitLab project | "Merge request" on a GitLab project: the words its users know. A string from the host kind | 50%: product shape, the owner's call | | |
| D7 | Is "Continue with GitLab" sign-in in this project? | Yes; no, a later auth change | No. Sign-in is identity; an enterprise more likely signs in with its own SSO | 70%: SSO is the enterprise ask; changes if GitLab-only teams need it to start | | |
| D8 | The credential kind `github_token` | Rename to `git_host_token` with a host; keep it and add `gitlab_token` | Rename, with a migration and the host as a field | 70%: one kind a host would grow with every adapter | | |

## Out of scope

- Gitea, Forgejo, Bitbucket and Azure DevOps adapters: the interface allows them, D1 decides when.
- Webhooks: polling stays (H10).
- Moving a project from one host to another, or mirroring between hosts.
- Signing in with a git host other than GitHub (D7).
