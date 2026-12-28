# Git

Pull requests, the integration branch and merges, as built on the git host.

The broker works on GitHub through a GitHub App of its own, installed on the repositories projects may use. The
owner makes it in the app, or the operator with `mise run configure --github-app` (GitHub's manifest flow), and either
writes its id and key where the broker reads them ([run-a-broker.md](run-a-broker.md#the-stack)); code in
`broker/pkg/github` and `broker/pkg/githubapp`. The App reaches only the repositories it is installed on, so a project
can name none until the owner installs it on GitHub.

## Pull requests and changes

A thread working in the project's repository starts from its integration branch, `zeus/integration`
(`RunAssigned.base_branch`): it comes with the one fetch of the daemon's clone that threads starting together share, and a
checkout named with `-repo` fetches it into the fresh worktree. `open_pull_request` without a `base` targets it. The coordinator merges those pull requests there itself
([coordinator.md](../agents/coordinator.md#what-it-does-and-cannot-do)); merging into the default branch stays yours, as below. A thread's
result is its pull request: `report_output` takes a pull request or a link and refuses a file, telling the agent to
commit it and open a pull request ([agents.md](../agents/agents.md#worker-sessions)).

```mermaid
flowchart LR
  def[Default branch] -->|made with the project| int[zeus/integration]
  int -->|a fresh worktree starts there| t1[A thread's branch]
  int --> t2[Another thread's branch]
  t1 -->|"open_pull_request, merged by the coordinator"| int
  t2 -->|"open_pull_request, merged by the coordinator"| int
  int -->|"integration.propose, merged by you (pr.merge)"| def
```

A pull request is a link in the sentence that names it and a row under the message, a thread's unpushed work is a card
under its last message, and both open one page (contract 21). Code: `project/forge/`, requests in
`project/side/git.go`.

- **Naming.** Agents write `[#142](pr:<owner>/<repo>#142)` (their briefs say so); an address on the code host counts
  too. Before an agent's message is stored, a link to a pull request that is not the project's own becomes a plain link
  (`forge.Links`). The project's own are those on its repositories and those its threads opened.
- **Following.** The first time a stream names a pull request, the broker reads it, keeps it (`pull_requests`, and
  `pull_request_streams` for the streams that name it) and sends `pr.changed` (id `pr:<repo>#<number>`) there. It is
  sent again, to every one of those streams, whenever what GitHub says differs. Open and draft ones are asked about
  every `-pull-poll` while an app has such a stream open and every `-pull-idle` otherwise; merged and closed ones stop.
- **Checks.** Check runs and commit statuses on the head become `passed`, `failed`, `running` or `none`. They are read
  with a token of their own, so when the GitHub App may not read checks everything else still works: the summary is
  `unknown`, `pr.checks` answers `denied`, and the broker asks again after ten minutes.
- **The page.** `pr.get` asks GitHub now. `pr.files` reads a page of files with their patches (each cut at 400 KB, at a
  line end) and `pr.checks` the checks; neither is stored.
- **Integration.** `integration.get` says how many commits the integration branch is ahead of the default branch and
  which pull request between them is open; `integration.propose` opens it ("Integration into main"), or answers the
  open one. The web shows both beside the code in the project's settings and opens the pull request's page to merge it.
- **Merge.** `pr.merge {head_sha}` is an app request only, and the only way into the default branch. The broker asks GitHub first and refuses with a reason when
  the pull request is not open (`not_open`), a check failed or runs (`checks_failed`, `checks_running`), the head is not
  the one you looked at (`head_moved`), or GitHub says no (`blocked`). With checks `unknown` GitHub's own branch rules
  decide. Merges and refusals are audited.
- **A thread's changes.** When a turn is saved, the daemon counts the work against the commit the thread started from
  (`Thread.changes`) and puts the files, with secrets redacted, in the checkpoint as `changes.json`. `thread.diff` asks
  the thread's computer (`DiffGet`, answered with `DiffReport` within 10 s, inside the 15 s the broker's relay gives
  a project's computer) and falls back to that file, so the page works with the computer off or silent: `source` is
  `live`, `saved` or `none`.
- **Quotes.** `thread.send` takes the lines you held, `quote {path, start_line, end_line, side, text}`. The message
  keeps them and the agent reads them above your words.

A merge into the default branch, `pr.merge`, is checked in this order:

```mermaid
flowchart TD
  m[pr.merge with head_sha, from an app] --> o{Open?}
  o -- no --> r1[not_open]
  o -- yes --> c{Checks}
  c -- "failed or running" --> r2[checks_failed or checks_running]
  c -- "passed, none or unknown" --> h{The head you looked at?}
  h -- no --> r3[head_moved]
  h -- yes --> g{GitHub allows it?}
  g -- no --> r4[blocked]
  g -- yes --> done[Merged and audited]
```
