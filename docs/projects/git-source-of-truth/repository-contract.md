# Phase 1 contract: a project's one repository

The wire and record shape of [phase 1](coding-checklist.md#phase-1-one-repository-a-project), fixed before either end is built.
It becomes `proto/` and a migration in the build. Design: [README.md](README.md).

## On the wire

| Message | Field | Meaning |
| --- | --- | --- |
| `Project` (`common.proto`) | `string repository = 30` | `owner/name` on GitHub. Empty only for a project made before this phase |
| `Project` | `repos = 6` | Stays until phase 9, for apps not yet updated: it holds `repository` alone once one is set |
| `ProjectCreate` (`projects.proto`) | `string repository = 11` | Required. A repository the broker's GitHub App can reach, or the name of the one to make |
| `ProjectCreate` | `bool make_repository = 12` | Make `repository` (private) through the App instead of naming one that exists |
| `ProjectUpdate` | `string repository = 13` | Sets the repository of a project that has none. A project that has one keeps it: another value is refused |
| `RepositoryList` (new request) | none | Answers `Repositories`: every `owner/name` the App's installations reach, each with `taken` when a project already has it |

`RepoList` (the checkouts on your workers) stays for the worker's page and is no longer what New Project reads.

## Refusals

| Code | When |
| --- | --- |
| `repository_required` | `project.create` with no `repository` |
| `no_github_app` | The broker has no GitHub App (D9) |
| `repository_unreachable` | The App has no installation that reaches the repository, or it cannot push there |
| `repository_taken` | Another project of the workspace has the repository (D17) |
| `repository_fixed` | `project.update` names another repository for a project that has one |
| `repository_exists` | `make_repository` for a name that is taken on GitHub |

## The record

`projects.repository text not null default ''`, with an index that is unique where it is not empty. The migration
sets it for every project whose `repos` holds exactly one entry and leaves the others empty (D10): the apps ask you
to choose for those, and their threads run as they did.

## Who checks what

- The project side checks the shape (`owner/name`), `repository_required`, `repository_taken` and
  `repository_fixed`: it has the rows.
- The broker checks the App: reach, push, and making the repository. The project side asks it through the seam
  (`CheckRepository`, `MakeRepository`), as it asks for a lease.

## The clone

The coordinator's computer keeps `<state>/project/<project id>/repo`, a clone made with a token the broker's App
mints for that repository alone, granted to that computer as a run's git token is today. It is made when the project
is, fetched before each wake, and made again on the new computer when the coordinator's computer changes. Phase 1
only keeps it current; nothing reads it until phase 2.

## Tests and fixtures

Every end-to-end stack starts with the fake GitHub App (`e2e/go/codehost`), and the helpers that make a project
(`kit` in `e2e/go`, `broker.project` in `e2e/web`) make its repository on the fake host first. The 48 Go and 64 web
call sites go through those helpers or are moved to them.

## Open before the build

| # | What | How it is settled |
| --- | --- | --- |
| S6 | Whether a GitHub App can make a repository in a personal account, not only in an organization | A spike against GitHub with a test App. If it cannot, `make_repository` is offered for organizations only and the sheet says so |
| W1 | The seam, `common.proto` and migration `00031` are being changed by web-navigation phase 4, uncommitted | This phase's code starts from the commit that lands it; the migration here takes the next free number |
