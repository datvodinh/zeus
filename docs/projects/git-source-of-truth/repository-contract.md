# Phase 1 contract: a project's one repository

The wire and record shape of [phase 1](coding-checklist.md#phase-1-one-repository-a-project), fixed before either end is built.
It is now `proto/` and migration `00032_project_repository.sql`, and this page says what was built. Design:
[README.md](README.md).

## On the wire

| Message | Field | Meaning |
| --- | --- | --- |
| `Project` (`common.proto`) | `string repository = 30` | `owner/name` on GitHub. Empty only for a project made before this phase |
| `Project` | `repos = 6` | Stays until phase 9, for apps not yet updated: it holds `repository` alone once one is set |
| `ProjectCreate` (`projects.proto`) | `string repository = 11` | Required. A repository the broker's GitHub App can reach, or the name of the one to make |
| `ProjectCreate` | `bool make_repository = 12` | Make `repository` (private) through the App instead of naming one that exists |
| `ProjectUpdate` | `string repository = 13` | Sets the repository of a project that has none. A project that has one keeps it: another value is refused |
| `RepositoryList` (`frames.proto` request 170) | none | Answers `Repositories` (response 70) |
| `Repositories` | `app = 1`, `repositories = 2`, `owners = 3` | Whether the broker has a GitHub App, every repository its installations reach, and the organizations it may make one in |
| `Repository` | `name = 1`, `private = 2`, `taken_by = 3` | `owner/name`, and the id of the project that has it, if one does |
| `GitCredentialGet` (`logins.proto`) | `string project = 5` | The coordinator's computer asks for its project's clone credential |
| `GitCredential` | `string url = 4` | The repository's HTTPS URL, for that clone |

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

- The project side checks the shape (`owner/name`, stored in lower case), `repository_required`, `repository_taken`
  among its own rows, and `repository_fixed`.
- The broker's gateway checks `repository_taken` across every home (the broker's own projects and those each computer
  holds, archived ones too) before it routes `project.create` or `project.update`, and fills `taken_by` in
  `Repositories`: only it sees every project.
- The broker checks the App: reach (an installation token for that repository alone), push (`permissions.push`),
  and making the repository. The project side asks it through the seam (`github.repositories`,
  `github.make_repository`, `github.repo.can_push`), as it asks for a lease.
- A workspace beside the broker's first uses the App only for a repository its own GitHub connection can push to
  (`github.Gate`), and may not make one through it: it makes the repository on GitHub and names it.

## The clone

The coordinator's computer keeps `<state>/project/repos/<project id>`, a clone made with a token the broker's App
mints for that repository alone. The daemon asks `GitCredentialGet{project}`: the broker routes it to the project's
home, which answers only the computer that runs that project's coordinator, with a stand-in for the token and the
URL; the broker fills the real token on its way to that computer, as for any grant. git gets the token through
`http.extraheader` in its environment, never on its command line or in the clone's config. The clone is made at the
project's first coordinator turn and fetched beside each turn after (never holding the turn up), and is made on the new
computer at its first turn there when the coordinator's computer changes.
Phase 1 only keeps it current; nothing reads it until phase 2.

## Tests and fixtures

Every end-to-end broker starts with the fake GitHub App (`e2e/go/codehost`, owner `acme`, with `acme/web`), unless
the test brings its own or asks for none (`stack.Options.NoGitHubApp`). A project made by a helper (`kit.NewProject`,
`stack.NewRepository` in `e2e/go`, `broker.project` in `e2e/web`) has the App make a new repository with a random
suffix; a test that needs its repository to exist first names `acme/web` or makes one (`Host.NewRepo`,
`broker.repository` in `e2e/web`).

## Settled before the build

| # | What | How it was settled |
| --- | --- | --- |
| S6 | Whether a GitHub App can make a repository in a personal account | It cannot: GitHub's API makes one for an App only in an organization (`POST /orgs/{org}/repos`). `Repositories.owners` lists organizations only, and the sheet offers to make one only when there is one |
| W1 | Web-navigation phase 4 changes the seam, `common.proto` and migrations `00031` and `00033` | This branch's migration is `00032` and takes the next free number when it is rebased onto phase 4 |
