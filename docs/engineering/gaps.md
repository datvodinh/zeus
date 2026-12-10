# Design vs built

Every known place where the design (the interaction contract, the architecture page, project rules) says
more than, or something different from, the code on `main`. Last checked against the code on 2026-12-10. Remove an
entry in the pull request that closes it, and add one in the pull request that opens it.

Each table says what the design says, what is built, and (where it helps) the code to look at. Code paths start at the
repo root. The iPhone app was built first, and the web app now copies the Mac app screen for screen
([apps.md](../product/apps.md#web-app)): most rows that end in `apps/pwa/app` are what it has yet to copy.

| Section | What it lists |
| --- | --- |
| [Security](#security) | Checks and isolation the design promises that the code does not enforce yet |
| [The coordinator on your machine](#the-coordinator-on-your-machine-2026-11-30) | What of [the broker as a control plane](../product/infrastructure/README.md#the-broker-is-a-control-plane) is built: the coordinator machine, standby, records and sign-ins on your own machine |
| [Git as the source of truth](#git-as-the-source-of-truth-2026-12-06) | What of [the git-as-source-of-truth design](../projects/git-source-of-truth/design.md) is built: one repository and one S3 folder a project, durable state in `.zeus/`, connectors, the coordinator integrating pull requests |
| [Persistent agents](#persistent-agents-2026-12-10) | What of [the product model](../product/model.md) is built: lasting agents, the coordinator as an agent, a thread's agent and requester, pins, mailboxes, outside events |
| [Team workspaces](#team-workspaces-2026-12-10) | Members of a workspace, a shared chat, rules and approvals by role |
| [Usage](#usage-2026-12-10) | Meters per account, usage records, no credit limit, warnings, a backup at a limit, pools, stop switches |
| [Machines and operations](#machines-and-operations) | Installing, moving, storing, releasing |
| [Threads from threads, desktops and delegation](#threads-from-threads-desktops-and-delegation-contract-14-designed-2026-11-27) | Threads started from threads, the Screen list, real screens |
| [Live thread cards and steps](#live-thread-cards-and-steps-contract-15-designed-2026-11-27) | The checklist step and thumbnail on cards, the steps list |
| [Agents on their own, questions only](#agents-on-their-own-questions-only-contract-16-2026-11-27-broker-built) | Network settings and question panels in the apps |
| [Sign-ins on each worker, real model lists](#sign-ins-on-each-worker-real-model-lists-contract-17-2026-12-06) | Sign-ins made and kept on each worker, limits, meters, model lists, effort |
| [Projects as a chat list](#projects-as-a-chat-list-contract-18-2026-11-27-broker-built) | Read marks, removed rows, notifications |
| [Short answers and message actions](#short-answers-and-message-actions-contract-19-2026-11-27-broker-built) | Reactions, replies, forwards, edits and deletes on the web |
| [Git in the chat](#git-in-the-chat-contract-21-2026-11-30) | Pull requests and changes in the chat |
| [The web app's navigation](#the-web-apps-navigation-2026-12-06) | What of the web navigation project is still open: VS Code on a worker, what a worker says of itself, connections |
| [The web app as the Mac's window](#the-web-app-as-the-macs-window-2026-12-07) | Where the web's copy of the Mac window differs |
| [Memory and project files](#memory-and-project-files) | The Files panel on the web, thumbnails |
| [Protocol and clients](#protocol-and-clients) | Wire fields nothing reads, the desktop's broker, appearance |
| [The Mac app](#the-mac-app-mac-spec-v11-designed-2026-11-28) | What of the Mac design is built differently or not reviewed |

## Security

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Machine key in the OS keystore | macOS login Keychain, Windows DPAPI | `machine.key` file (0600) on every OS | `worker/daemon/utils/keystore` |
| Agent sandboxes | Every agent in a sandbox by default: a container per thread for commands, a Cua sandbox for computer use, Linux containers on a Mac; the host only when the coordinator asks with a reason, on a computer whose host-runs switch is on ([agent sandboxes](../projects/agent-sandboxes/README.md)) | Terminal agents run as the daemon's user on the host; Linux gets a network namespace only (bubblewrap); computer desktops are Linux Cua containers only | `worker/daemon/runner/sandbox.go`, `worker/sandbox` |
| Egress enforcement off Linux | Every connection through the proxy | On macOS and Windows the proxy is only set via `HTTP(S)_PROXY` | `worker/daemon/runner/start.go` |
| Grok Build sandbox-only | Grok runs only where its network is enforced, because its hook fails open | Placement does not restrict it | `project/threads/place.go` `harnessesWithRoom` |
| Computer action classes | `cu_action:send`, `buy`, `delete` are on the short list and always ask ([agents/approvals.md](../product/agents/approvals.md#approvals-and-policy)) | The daemon reports every computer action as plain `cu_action`, and no rule asks for it, so every computer action is allowed | `worker/daemon/hook/hook.go`, `policy` |
| Task tokens | Each run gets a scoped task token | `RunAssigned.task_token` exists on the wire and is never set; runs are identified by the daemon's mTLS identity and `ownRun` | `proto/protocol/v1/runs.proto`, `project/threads/place.go` |
| Lease expiry | Short-lived credentials: the daemon deletes the run's env file when a lease expires, its thread resolves or it is revoked ([connectors](../projects/connectors/README.md#an-env-file-approved-once-per-thread-2026-12-10)) | Lease expiry is recorded; a value already in a process env lives until the process ends (revocation ends the run). A connection with hosts is never in the process: its proxy holds the values for the run | `broker/pkg/lease`, `broker/pkg/credentials` |
| Values out of the agent's context | A secret never enters an agent's context: the agent sources a read-only env file and every value is redacted from command output and the transcript; stand-ins go ([connectors](../projects/connectors/README.md#an-env-file-approved-once-per-thread-2026-12-10)) | Only connections with hosts: env vars, secrets, SSH keys, logins and plain connections reach the run as values. gRPC and HTTP/2 from the agent to a connection's host do not work (the proxy speaks HTTP/1.1 to the run there); WebSocket frames are not swapped; a Go client on macOS does not trust the run's CA and fails. The connectors project (P2, P3) moves SSH keys to an agent socket and the other kinds into connections | `worker/daemon/egress`, `worker/daemon/runner/connectors.go` |
| The first daemon download is checked | The install script runs the daemon only after checking it against the signed release manifest. The CA pin and the release key the daemon pins at install are compiled into that binary, so they are only as good as the download | `install.sh` and `install.ps1` download `daemon-<os>-<arch>` from `<public-url>` and run it with no checksum or signature check; the download is trusted on the public address's web TLS alone. Signed manifests are checked only for later updates (`DaemonUpdate`) | `broker/pkg/fleet/install.go`, `worker/daemon/update` |
| Pairing shows which computer you approve | The daemon prints a short fingerprint of its machine key while it waits, and the "approve this computer" card shows the same fingerprint, so you approve the computer you ran the command on | The card shows the name, OS and role. The name is the setup code's or, without one, what the computer says of itself, so someone who uses a leaked code first gets a card that looks like yours; your own computer then fails with "code used" | `project/inbox/approvals.go` `RequestPair`, `worker/daemon/pair.go` |
| Approving a computer asks for step-up | Approving a new computer, which then gets runs and their leased secrets, needs a fresh passkey or the session's device key, like the other sensitive actions | Neither the Inbox card nor Machines (`machine.decide approve`) asks for one: a stolen session cookie can make a setup code and approve its own computer ([infrastructure/identity.md](../product/infrastructure/identity.md#machine-identity)) | `project/inbox`, `broker/pkg/fleet/machines.go` |
| Keys outside the broker | Every key the broker holds is kept by a key manager in production | The vault's key and the machine CA's key can be in OpenBao (`-bao`). The blob key (`blob.key`) and the setup token are still files in the data folder, and a `ca.key` taken into OpenBao stays on disk until you remove it; the stacks unseal OpenBao with a key file, which protects only if kept away from OpenBao's data | `broker/pkg/vault`, `broker/pkg/pairing`, `project/blob`, `deploy/openbao/server.hcl` |
| Sign-in audit | Every sign-in audited | Sign-ins are not written to `audit` | `broker/pkg/auth` |
| Desktop CSP | | `tauri.conf.json` sets `csp: null` | `apps/pwa/desktop/src-tauri` |

## The coordinator on your machine (2026-11-30)

| Gap | Design | Built |
| --- | --- | --- |
| Standby and a project that moves with its records | An optional standby machine takes over when the coordinator machine is away; moving a project copies its records (`coordinator_state: moving`) | You choose the machine in New Project and move it from the Coordinator page (contract 20), and the records follow the move. A standby can be chosen for a project (`project.update`, `coordinator_standby`; the broker and the wire only), and it keeps a sealed copy of the project that follows it ([infrastructure/hosts.md](../product/infrastructure/hosts.md#the-standbys-copy)). The copy is the whole project each time (no differences), and a copy of a project that was since removed is not cleaned up. When the project's computer stays away the standby takes the project over, and gives it back when that computer returns ([infrastructure/hosts.md](../product/infrastructure/hosts.md#the-standby-takes-over)). Left: what the first computer did after the last copy is set aside in a sealed file that nothing reads or merges; a standby does not take over a project it has no copy of, or one in another schema version; the wait starts again after a broker restart; the `moving` state is not sent; an app that showed what the first computer wrote after the last copy keeps showing it until the chat is opened again; and clearing a standby whose computer is removed. The apps have the Standby row and the status lines (web, iPhone, Mac) |
| The broker stores no conversation | Chat, threads, the event log, the Inbox, policy, placement, schedules, memory and files live on the coordinator machine; the broker relays | A project with a coordinator computer that can open a database keeps all of it there; the broker's Postgres still has the tables, and holds a project with no such computer. The machine opens the database the records live in and runs the project side on it ([infrastructure/workers.md](../product/infrastructure/workers.md#records)): the full schema, and a mirror of your computers and settings that the broker keeps current over the tunnel (`HostFrame`). With `-records-on-host` (on by default), a new project is created there and its chat and coordinator turns go through the broker without being stored in it ([infrastructure/hosts.md](../product/infrastructure/hosts.md#a-project-on-its-computer)). Its threads run on any of your computers, move when one dies, and its approvals and questions are in the one Inbox. Its files, covers, step pictures and the checkpoints a move carries pass through the broker in pieces and are kept only on that computer. The broker shows the screens of its threads as it shows any screen. Not built for such a project: one say across places on which agent has a computer's real screen, and one count of a subscription's running threads across the places that hold projects (each counts its own against the limit). The `inbox` and `projects` events of such a project are kept in the broker's memory only and read again from its computer after a restart, so while that computer is off after a broker restart its Inbox cards are not shown. The broker also carries each project it still holds to its coordinator's computer once nothing of the project is in flight ([infrastructure/hosts.md](../product/infrastructure/hosts.md#a-project-the-broker-held)). When you choose another coordinator computer for a project on a computer, its records follow. The control side (sign-ins, secrets, your computers, the relay) asks a project's computer for the threads and runs it needs instead of reading its own tables (`side.call`). A new project you named no computer for is created on the computer its coordinator would take, and a held project with no computer takes the first one that can host as soon as it connects, so the broker holds a project only while none of your computers can take one. Not built: dropping the project tables from the broker (they stay for that wait, and for a broker run with `-records-on-host=false`), and what becomes of a project when the computer that holds its records is removed (it stays listed as away; it needs the backup and standby of the next step) |
| Sign-ins on the coordinator machine | Harness subscription sign-ins are found and saved only on a coordinator machine and handed to your other machines sealed; the broker never stores one | Replaced on 2026-12-06: no sign-in is handed between computers. Each worker runs its agents on its own sign-in or keys, and the broker never stores one ([infrastructure/harnesses.md](../product/infrastructure/harnesses.md#sign-ins-and-limits)) |
| Grants for other secrets | The machine that runs a harness gets env sets, API keys and git tokens from the secrets service against a grant the coordinator machine signs | Built ([infrastructure/security.md](../product/infrastructure/security.md), Secrets): the computer that holds a project gets stand-ins, and the broker puts the values in on the way to the computer the signed grant names. The grant names the computer, not the run, so the project's computer can grant a secret to any of your computers the credential's scope allows. Env sets are the credentials of an environment; there is no separate object or screen for a set |
| Everything through the relay, sealed | Every project request and event crosses the relay, sealed end to end; tokens signed by a key apart from the CA | The relay carries one call, `host_info`, with a token the computer checks ([infrastructure/identity.md](../product/infrastructure/identity.md#relay-tokens)); the call is not sealed, the CA key signs the tokens, and chat, threads and events still end at the broker |
| Backup | An encrypted copy on the standby, a sealed backup | The standby's copy, sealed with a key that computer holds. The broker keeps a sealed backup of each project once a backup key is set (`backup.key_set`), made on the project's computer and opened only by the recovery phrase ([infrastructure/hosts.md](../product/infrastructure/hosts.md#the-sealed-backup)). A backup is restored onto another of your computers when the project's computer is away or gone (`backup.restore`). The apps make the phrase, show each project's backup and restore with the phrase (web, iPhone, Mac; contract 20). While it is restored the apps read "Restoring on mac-studio", and the chat then says which backup it was. Left: the time in that line is the broker's word (it is not inside the sealed backup); the web app follows the project list a little late, so a restore of under a second does not show the restoring state there; the apps must check a computer's box key against the CA before sealing for it; a backup in an older schema version than the computer's records is refused; a backup is the whole project each time; the backup of a project that was removed stays until backups are turned off; one key for the whole broker until workspaces (each workspace gets its own key and its own folder); a computer takes the key from the broker's word |
| Several workspaces on one broker | Each workspace apart from the others, a key and CA per workspace | Built: a schema, a data folder, a CA, a vault key and a server per workspace (`broker/internal/gateway/workspaces`), made by the operator with `broker workspace add`. The GitHub App is the broker's: a workspace beside the first gets its tokens only for a repository its own GitHub connection can push to (`github.Gate`). Left: every workspace with an owner is open in memory from the start (a pool and timers each); one person belongs to one workspace; a workspace cannot be removed; mail, APNs and LiveKit are the broker's, shared |
| Coordinators talking to each other | Coordinators of one owner's projects message each other through the relay | Built (`list_projects`, `message_project`; [agents/coordinator.md](../product/agents/coordinator.md#coordinators-messaging-each-other)). A message to a project whose computer is away is refused, not held until it is back. The apps show it with the line they have for a peer message ("from Alpha (peer)" on the web); no design of its own yet |
| `coord.hello` | Gone with the coordinator service | The message is still in `proto/` and nothing sends or answers it; it leaves with the next wire change |

## Git as the source of truth (2026-12-06)

[The design](../projects/git-source-of-truth/design.md) is approved and paused after its fourth phase. The
interaction contract still says what is built: each row's step changes its contract section too (the design's
"What this changes").

| Gap | Design | Built |
| --- | --- | --- |
| One repository a project | Every project has exactly one git repository on your git host, and it is required | Built for new projects: `project.create` needs one repository the broker's GitHub App reaches and may push to, or has the App make it, and no two projects share one; the coordinator's computer keeps a clone ([infrastructure/workers.md](../product/infrastructure/workers.md#the-projects-clone)). A project made before may still have none or several until it chooses one (the chat's banner on the web; the Apple apps have no banner yet), and its threads run as they did. The App makes a repository in an organization only, as GitHub allows. `repos` stays on the wire until the apps read `repository` only |
| The git host is an adapter | A worker uses git; the control side reaches the host's API (tokens, pull or merge requests, checks, making a repository, files without a clone, links) through one host-neutral interface with a GitHub and a GitLab implementation ([infrastructure/README.md](../product/infrastructure/README.md#git-is-the-record-the-git-host-is-an-adapter), [the git-host-adapter project](../projects/git-host-adapter/README.md)) | GitHub only. `seam.GitHub` is the one seam: its repository half is nearly neutral, but tokens are GitHub App installation tokens, `project/forge` decides conflicts and refusals from GitHub's HTTP statuses, a repository must be `owner/name`, links are GitHub's (`forge/mentions.go`, and the apps build `github.com` commit links), the fallback credential is `github_token`, and the workspace gate is inside `broker/pkg/github` |
| One S3 folder a project | Every project's binaries are a folder in an S3 bucket that every worker mounts read-write with rclone, stored as they are ([infrastructure/README.md](../product/infrastructure/README.md#workers-share-files-through-git-and-s3)) | Project files are sealed blobs per project, on the broker's disk unless `-s3` is given ([infrastructure/run-a-broker.md](../product/infrastructure/run-a-broker.md#s3)) |
| Durable state in `.zeus/` | Memory, schedules, policy, the project's instructions and thread summaries are Markdown or YAML in `.zeus/` in the project's repository; only the live streams (chat, the event log) stay in the records database | The instructions (`.zeus/instructions.md`) and thread summaries (`.zeus/threads/<id>.md`) are committed to the integration branch through the GitHub App, waiting while GitHub is away ([infrastructure/storage.md](../product/infrastructure/storage.md#storage)). Memory entries are files too, with the records as their index (the next row). Schedules and policy are still rows in the records database ([infrastructure/workers.md](../product/infrastructure/workers.md#records)). The web app shows changes not pushed on the coordinator's page; the Apple apps do not |
| Memory as files, a project's only | Memory is files a person can read and review; there is no workspace memory | Built on the broker: entries are files in `.zeus/memory/`, the records their index, workspace entries copied into each project, and a proposal is a pull request ([agents/coordinator.md](../product/agents/coordinator.md#project-memory)). The apps have no memory screen: the project folder's `memory/` is still rendered from the index and read-only until the folder moves to `.zeus/files/` (phase 6) |
| Project files in the repository | The project's files are files under `.zeus/`: text in git, every binary in S3 with a reference file in git. Git history is their versions | A synced folder outside git, every file a sealed blob whatever its size, with its own kept versions (10 a file, 30 days), `.trash/` and conflict copies ([apps.md](../product/apps.md#project-files)) |
| The repository on your git host | The repository is pushed with `.zeus/`, and the secret scanner guards every commit to it | Nothing pushes `.zeus/` but the GitHub App's commits of the instructions and thread summaries; an agent's own `git push` is allowed unless it goes to the default branch, which asks ([agents/approvals.md](../product/agents/approvals.md#approvals-and-policy)), and the secret scanner checks only what a checkpoint commits |
| Thin Postgres | Postgres holds worker state, sign-in and permissions, plain CRUD and the live streams | The broker's Postgres is close, but it also holds the sealed credential values and any project no computer could take; the records database holds all agentic state |
| Connectors | A secret is a connector: a group of key-value pairs with a description of the external system and what it is for, the workspace's. A person approves it once per thread; a schedule names its own | The shape is built as the connection (2026-12-06): a description, up to 32 values and the hosts they are used at; a run gets stand-ins that its egress proxy swaps for the values on the way to those hosts (2026-12-07, [infrastructure/secrets.md](../product/infrastructure/secrets.md#secrets-the-vault-and-leases)). Its values are still sealed in Postgres (`credential_values`), not in OpenBao's key-value store. "Connector" names the line joining a thread's posts in the chat |
| OpenBao is the secret store | Secret values are stored in OpenBao only, and a broker needs it | OpenBao is optional and holds only the key that seals (`-bao`, Transit); the sealed values are in `credentials.value_sealed` and, for a Connection's values, `credential_values.value_sealed` in Postgres ([infrastructure/secrets.md](../product/infrastructure/secrets.md#secrets-the-vault-and-leases)) |
| Secrets out of an agent's context | Best effort on every path: an env file the agent sources, never prints, and output redacted of every value | The control side holds no model key or sign-in: each worker keeps its own, in its own environment and the agent's own files. A Connection bound to hosts reaches the run only as stand-ins its proxy swaps (`worker/daemon/runner/connectors.go`); every other task secret is an environment variable of the run, which the agent can read |
| Results as pull requests | Agents pass detailed reports and results as pull requests | A thread's posts are already notices (280 characters, milestones only), but details go in a file with `report_output` ([agents/threads.md](../product/agents/threads.md)) |
| The coordinator integrates | Threads open pull requests against the project's integration branch; the coordinator, an agent with a git workspace of its own, merges there, resolves small conflicts itself and sends the rest to the thread, and merges the default branch into the integration branch each time it moves. Only you merge into the default branch ([persistent agents](../projects/persistent-agents/README.md#the-coordinators-workspace-2026-12-10)) | Built on the broker and the web app ([agents/coordinator.md](../product/agents/coordinator.md#what-it-does-and-cannot-do)). The coordinator has no git of its own, so the thread that opened a conflicting pull request resolves it. The Apple apps show where a pull request merges but have no integration group yet. A project from before with no repository has no integration branch |
| Work in flight in git | Git is the source of truth for a project's work | A thread's branch is a worktree of a checkout on the worker (`-repo name=path`, which needs no origin); a move carries it as a sealed checkpoint (a git bundle, or a tar with no repository), and the git host sees it only after an approved push ([audit](../audits/git_source_of_truth_2026-12-06.md)) |
| No special tools, readable formats | State is Markdown or YAML an agent edits as files | Nine memory tools and six schedule tools, one set a table; schedules, policy and a project's memory settings are JSON columns |
| Backup and standby cover the streams only | The standby's copy and the sealed backup hold the live streams | Both copy the whole records database, agentic state included |

## Persistent agents (2026-12-10)

[The product model](../product/model.md) describes agents as lasting members of a project; the design is in
[the persistent-agents project](../projects/persistent-agents/README.md) and what the code does was checked in
[its audit](../projects/persistent-agents/audit_code_2026-12-10.md). None of it is built.

| Gap | Design | Built |
| --- | --- | --- |
| The agent | A lasting member of a project: a role, needs of a worker, permissions, its own notes, a mailbox; files in `.zeus/agents/<name>/` | No such object. The acting unit is the thread; `Agent` on the wire is a harness and model setting (`proto/protocol/v1/common.proto`, `project/agents`) |
| "Agent" in Settings is "Harness" | The setting of a CLI and model is a harness | Still named Agent on the wire, in the broker and in every app |
| The coordinator is an agent | The agent holding every permission, its mailbox the project chat | A runtime of its own: wire messages, a daemon package, a tool list, a brief and a state table (`project/chat`, `worker/daemon/coordinator`) |
| A thread's agent and requester | A thread is addressed to an agent and comes from a requester, who accepts its result | A thread has neither; agent-started threads keep their starter internally |
| The agent says ready | The agent says the goal is met; the requester accepts or reopens | The broker sets `review_ready` when a turn leaves outputs; only you or the coordinator resolve or reopen (`project/threads/state.go`) |
| A pin | Work held to one worker, with a reason | `needs.prefer` only ranks; a schedule's machine is a preference too (`project/schedules/tick.go`) |
| The worker's facts and the roster in the brief | A run is told its worker's OS, hardware and apps, and the other agents with their roles | The brief has the thread, project memory and a board of threads |
| Mailboxes and outside events | A message wakes an idle agent; so do health facts from workers that match its runbook, then CI failing or a webhook, as outside input | Wakes exist for the coordinator only; no outside event wakes anything |
| Grants | A permission in an agent's file, in force once a person approves it; deleting data and secrets never grantable | Policy is one list for every agent; capability writes always confirm |

## Team workspaces (2026-12-10)

[The product model](../product/model.md#who-it-is-for) names a small team as the first user;
[the team-workspaces project](../projects/team-workspaces/README.md) designs it. None of it is built.

| Gap | Design | Built |
| --- | --- | --- |
| Members | A workspace has several members, who join by invite | One owner a workspace; sign-in accepts only that person ([overview.md](../product/overview.md#tenancy)) |
| A shared chat | A project's chat is shared by its members; the coordinator says who asked what | One person talks to the coordinator |
| Rules and approvals by role | Anyone asks; only members who approve make rules or approve | Rules cite the owner's message; approvals come from the owner's session |

## Usage (2026-12-10)

[The product model](../product/model.md#usage-designed) says usage is monitored, never limited;
[the usage project](../projects/usage/README.md) designs it after OpenBot's model. None of it is built.

| Gap | Design | Built |
| --- | --- | --- |
| Meters per account | A meter per signed-in account, every window the provider reports, on the `fleet` stream | A meter per harness and kind of sign-in; a project held on its computer keeps its meters there ([infrastructure/harnesses.md](../product/infrastructure/harnesses.md#usage-meters)) |
| Usage records | A record per turn: tokens and cost by thread, project, agent, model, account; kept as long as the project | Spend today only |
| No credit limit | Spend is shown, never capped | A $20 daily cap stops placing API-key runs |
| Warnings | A notification at 80% of a window and at its reset | A thread's pause text at the limit |
| A backup at a limit | Another account or harness with room, back after the reset | The thread pauses until the reset; only a worker running the same agent on its own key can take it sooner ([A limit without a fall-back](#sign-ins-on-each-worker-real-model-lists-contract-17-2026-12-06)) |
| Pools | Several accounts of one provider on a worker, fill first or spread | One sign-in of a harness a worker |
| Switches | Stop everything; pause a worker; pause one agent | None of the three |

## Machines and operations

| Gap | Design | Built |
| --- | --- | --- |
| Daemon as a service | LaunchAgent (macOS), `systemd --user` with linger (Linux), logon scheduled task (Windows); "Finish setup" list | The install scripts start `daemon run` with `nohup` / a hidden process; nothing restarts it after a reboot |
| Approval for host scripts | Switching a schedule's script to the `host` runtime is a widened grant that asks you (contract 12) | Every schedule is active as soon as it is made or changed, so the switch asks nothing; the script runs on the host only on a computer where `host_scripts` is on ([infrastructure/sandbox.md](../product/infrastructure/sandbox.md#sandboxing)) |
| Moves to a better machine | A thread can move when a better computer frees up | Moves happen only when a machine goes offline past `-move-after`, is revoked, or a held credential is revoked |
| Object storage | Everything the broker keeps as files is in object storage | Sealed blobs go to an S3 bucket with `-s3`. Sealed project backups (`<data>/backups/`) are still on disk, and there is no move from one bucket to another or back to disk |
| Production stack | One command brings up everything a broker needs | `mise run configure` runs the broker (with its own HTTPS for a domain), the web app's web server, Postgres, OpenBao and S3 on one computer (`compose.yaml`). LiveKit only in dev mode on a laptop (a server needs its own), no metrics, no backup job, and the images are built from the checkout |
| Release images and installers | ko + distroless images to GHCR with cosign and SBOM; GoReleaser installers; notarized DMG | The daemon's binaries are built by GoReleaser into Cloudflare R2 and onto its GitHub release, unsigned (signing stays offline) and not yet notarized for macOS; the broker image and the Mac app are TODO steps in `release.yml`. The Mac app has only a local install: `apps/apple/mac-install.sh` builds it on the Mac and copies it to Applications, signed for that Mac alone |
| CI on the server | Linux jobs run on the self-hosted Linux runner, GitHub's only when it is away ([ci.md](ci.md#where-a-linux-job-runs)) | No runner is registered and `RUNNER_STATUS_TOKEN` is not set: every Linux job uses hosted minutes |
| End-to-end on Linux | `mise run e2e:go` passes on Linux with the agent's network namespace on | Two tests fail there (2026-12-09): `connections` `TestTheAgentSeesAStandIn` and `forge` `TestCoordinatorMergesIntoIntegration`. The run's own loopback is not the host's, so the agent cannot reach the tests' fake hosts and fake GitHub on 127.0.0.1; on a Mac, with no namespace, both pass |
| Text before a coordinator tool call | Everything the host wrote before a tool call reaches the broker before it (PR 101) | `liveOut.settle` waits only for events already read from the host's output. The tool call comes over the tool socket, a separate pipe, so when it is read before the text still in the output pipe it goes first: 3 runs in 5 of `coordinator.TestAHostToolCallReachesTheBrokerAfterTheTextBeforeIt`, which is skipped until this is fixed unless `DAEMON_KNOWN_RACES=1` (`worker/daemon/coordinator/live.go`) |
| Apple unit tests | Unit tests in the Apple apps like every other module ([testing.md](testing.md)) | The Apple project has no unit test target; only the end-to-end UI tests (`e2e/apple`) |
| Windows worker | Verified | install.ps1 and the Windows download are tested; a real Windows worker is not |
| Held messages survive a broker restart | A message sent while a run's computer is away reaches that run | Held in the broker's memory (`project/threads/held.go`): after a broker restart the message is still in the thread, but the agent sees it only with the next message |
| Several brokers | Replicas (the scheduler claims with `SKIP LOCKED`) | Socket routing and approval waiters are in memory: one broker per database |

## Threads from threads, desktops and delegation (contract 14, designed 2026-11-27)

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| New Thread from a thread | New Thread in a thread's menu: a goal sheet that sends `thread.spawn` and opens the new thread | Built on iPhone; the web app has no menu item or sheet yet (iPhone first, Dat 2026-11-25) | `apps/pwa/app` |
| New thread from the Overview | The Overview's plus pushes an empty thread page; its first message sends `thread.spawn` with `project` | Built on iPhone; the web's Overview has no plus for it yet | `apps/pwa/app` |
| Machines > Screen in the apps | The Screen list under each computer (live thumbnails, who drives), opening the standing desktop, the control view | Built on iPhone (computer page, Screen grid, watch, Control view); the web app still has only Take Over on a thread | `apps/pwa/app` |
| Real screens (host) | Off until you turn it on (step-up); macOS ScreenCaptureKit + CGEvent, Linux X11 or the Wayland portal, Windows Desktop Duplication; agents only with a second switch | Built for Linux X11 (`-host-screen`, the two switches and control behind step-up: a passkey on the web, Face ID with the device key in the Apple apps; agents on it, iPhone Real screen group); not on macOS, Windows or Wayland, and the web app has no switches | `worker/daemon/`, `apps/pwa/app` |
| Desktops by default | The sandbox sidecar is set up at install wherever Docker or Podman exists; Finish setup says what is missing otherwise. Only a thread whose needs say `kind: computer` gets `computer_*` ([agent sandboxes](../projects/agent-sandboxes/README.md), D4) | Any agent on a computer with the sidecar gets `computer_*`, booting its desktop at the first call; the sidecar is still a flag you pass by hand (`-sidecar`), the install scripts do not set it up | install scripts (`broker/pkg/fleet/install.go`), Finish setup |
| Touch control on iPhone | Tap, drag, two-finger scroll, trackpad mode, key bar, paste; hand back after 2 minutes in the background | Take over sends click, type, key and scroll | `Features/Desktops/ControlScreen.swift` `TakeoverScreen` |

## Live thread cards and steps (contract 15, designed 2026-11-27)

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Live thread cards | Cards show the checklist step ("2 of 5") from `Thread.plan_now` and `plan_total`, and a live thumbnail from `Thread.desktop` | Broker built: `plan_now` and `plan_total` on `Thread`, sent with `thread.state` on the chat stream when they change. The iPhone and Mac apps draw the step count (thread posts and tags in the chat, the thread's header capsule); no card shows a live thumbnail from `Thread.desktop`, and the web app draws neither | `apps/apple` `Feed/FeedRow.swift`, `apps/pwa/app` |
| Steps list | `step` events merged from `cu_step` and `tool_call`, with label, why and a screenshot per computer step; `thread.steps`; `ScreenInfo.step_label` | Daemon and broker built ([agents/threads.md](../product/agents/threads.md#steps)): steps with label, why and screenshot, `thread.steps`, `GET /v1/threads/{id}/steps/{index}`, the caption on `ScreenInfo`. The iPhone thread sheet draws one step row per tool call from the feed; it does not read `thread.steps` yet, so tapping a step opens what the call showed rather than the screen as it was (Look back, with the Live capsule) | apps |

## Agents on their own, questions only (contract 16, 2026-11-27; broker built)

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Network and "ask before" settings in the apps | Settings > Network keeps a block list and an "only listed hosts" switch; an "Agents ask before" list can shrink the short list | The broker reads `Settings.network` (`blocked`, `only_listed_hosts`) and allows every other host; the apps have no Network screen yet and still show the credentials' "ask each time" switch, which no longer asks; the short list is fixed (capability writes, publishing, pushing to a default branch) | `apps/apple`, `apps/pwa/app`, `project/policy` |
| Question panels on the iPhone | Question panels in chat, thread and Inbox; live inline thread tags; the connector on thread posts; confirmations as panels instead of approval rows | Built on the iPhone and the web. Left: an answered Inbox panel goes when the broker settles it instead of staying 5 s after; a tag's working dot doesn't pulse (it is drawn inside the text); a needs-you tag opens the thread rather than scrolling to its question; the web still answers confirmations from their Inbox approval row too | `apps/apple`, `apps/pwa/app` |

## Sign-ins on each worker, real model lists (contract 17, 2026-12-06)

The broker stores no model credential and hands none on: each worker runs an agent on its own sign-in or on a key in
its daemon's environment, and says which agents are signed in on it ([infrastructure/harnesses.md](../product/infrastructure/harnesses.md#sign-ins-and-limits)).
The shared sign-ins of 2026-11-27 (one sign-in a harness, kept on one computer and sealed for the others) were
removed on 2026-12-06.

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Sign in from the app | Each agent signs in on the worker itself; the app shows where it is signed in | Built in the broker, the daemon, the web and the Apple apps. The app starts no sign-in: only a run that needs one raises the CLI's device sign-in (Codex, OpenCode's ChatGPT, Grok Build), and Codex's is offered once when a computer connects. Claude Code, Gemini CLI and the computer-use agent are signed in only by hand on the worker | `worker/daemon/logins/`, `broker/pkg/logins/` |
| A limit without a fall-back | At a limit the thread moves to another account or harness with room and back after the reset ([Usage](#usage-2026-12-10)) | The thread waits for the reset and nothing chosen is tried in its place, except by accident: a thread paused at a limit can be placed again at once on another worker that runs the same agent on its own key, because that worker's meter is `<harness>:api_key` and has room | `project/threads/place.go` |
| Meters | One meter per agent and kind of sign-in, shown to the apps | A meter lives where the project's records are: usage of a project held on its computer is kept there and does not reach the apps' `fleet` stream | `project/threads/leases.go` |
| Files from before | A computer keeps no sign-in for the others | The daemon does not clean up what the shared sign-ins left on a computer that ran them: `<state>/kept/`, the `homes/*-shared` folders and `homes/claude-code` | `worker/daemon/` |
| GitHub in onboarding | Nothing stored that a worker could hold itself | The onboarding step's GitHub row still stores a `github_token` credential | `apps/pwa/app`, `apps/apple` |
| The coordinator's quiet line | Speak of sign-ins, not logins | A host passed over for want of a sign-in still reads "Coordinator on Claude: no login for openai/gpt-5" (`apps/shared/client-core/src/screens.rs`) | `apps/shared/client-core` |
| The Apple apps | The same as the web: the signed-in lines, a machine's "Signed in" group, "Open Sign In" on a waiting thread, no in-app sign-in | Written and type-checked from a scratch build of the macOS sources only: not built with Xcode and not run in `e2e/apple`. `Client.workers` is loaded when a page opens and does not update live | `apps/apple` |
| Real model lists | A catalog per harness and sign-in, read from the CLI itself by a probe (`models.list`, `models.updated`), fetched again daily and on change | Built for the broker, daemon and web app (docs/product/infrastructure/harnesses.md, Model lists). The list is read again when a picker asks and it is over an hour old, not on a schedule or when a sign-in changes. Computer use has no list (it runs the adapter's own model). The iPhone picker (component 38) is built; its "Model for New Threads" setting reads Claude Code's list | `apps/apple` |
| Harness defaults and retired models | An empty model means the CLI's default; a saved model that left the catalog falls back with a quiet line | Built: an empty model is the CLI's default, and a run whose model left the list starts on the default with a Details line. The iPhone's thread Details shows the line; a harness page does not | `apps` |
| Model capsule | The input bar names the model and one sheet changes the model and the agent (design system 59) | Built on iPhone, iPad, Mac and the web for the project chat, a thread and New thread. The quiet line names the model by its id, not its display name. The web's Agent menu does not turn off an agent that is not signed in; its list says why it is empty instead. Thread Details still change the model only | `apps/shared/client-core`, `apps/pwa/app` |
| Effort | The picker's Effort row sets the reasoning effort for the model | Each model's `efforts` and `default_effort` are listed; nothing sends a chosen effort to a run yet, so the iPhone picker has no Effort row | `proto/`, adapters, `apps/apple` |

## Projects as a chat list (contract 18, 2026-11-27; broker built)

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Read mark per person | `project.read` moves your own mark; every device follows | One read mark per project, shared by the workspace's members (one person today), so `unread` on the `projects` stream is the same for everyone | `project/projects/rows.go` |
| Removed rows | `project.removed {id}` when a project is deleted | Projects can't be deleted yet, so nothing sends it | `broker/` |
| Rows in the apps | The iPhone's Projects tab is the chat list with the Mochi avatars (design system v1.8) | Built on the iPhone (rows, swipe and hold for Pin, Mute, Archive, read marks, Mascot picker). No place lists archived projects yet; the web sidebar has the rows and avatars but no menu to pin, mute or archive | `apps/apple`, `apps/pwa/app` |
| Question notifications | "Billing web · Fix currency asks", the question as the body, the options as actions, then Open | The push names the project and thread, never the question, with no actions | `broker/internal/server/devices.go`, `apps/apple` |

## Short answers and message actions (contract 19, 2026-11-27; broker built)

| Gap | Design | Built | Where |
| --- | --- | --- | --- |
| Web client | The web app shows reactions, replies, forwards, edits and deletes and their hold menu | The wire types are generated; the web app draws the messages as before, without marks or actions | `apps/pwa/app` |

## Git in the chat (contract 21, 2026-11-30)

| Area | Designed | Built |
| --- | --- | --- |
| Checks | The page lists a pull request's checks | Built; the GitHub App must be given Checks and Commit statuses (read) and its installation must accept them, and until then the page has no checks row |
| Desktop | | The Tauri desktop app shows the web's window over the app, not a window of its own |

## The web app's navigation (2026-12-06)

Designed in `docs/projects/web-navigation/` (the spec, its prototype and the plan's phases). On 2026-12-07 the owner
chose that the web app copies the Mac app screen for screen, so its sidebar, page names (Machines, Credentials) and
places follow the Mac ([apps.md](../product/apps.md#web-app)); what that project built on the broker, the daemon and
the pages stays, where the Mac puts it. The rows below are what of that design is still open.

| Gap | Design | Built |
| --- | --- | --- |
| VS Code on a worker | The Overview's Files tab is the full VS Code running on a worker you pick, shown in the page, with the thread's branch and the agent editing there | Built on the broker, the daemon and the web (2026-12-06) with a stand-in server in the tests; **not yet run against a real VS Code server**. Open: Files picks a worker, not a thread (the daemon opens a thread's folder when asked, no page asks); nothing names the agent editing; opening asks for no passkey, so a stolen session reaches a terminal on workers that offer an editor; the editor's token is in the server's command line for VS Code's server and openvscode-server; the editor's server is outside the egress proxy and the sandbox; the broker sees what it carries; not on Windows; not in the Apple apps; the stack (`compose.yaml`) sets no editor host ([infrastructure/security.md](../product/infrastructure/security.md#the-editor)) |
| Assets from the project's bucket | The images and videos in the project's S3 folder, as tiles with a detail column (size, dimensions, the thread that made it, Download, Copy link, Send to chat) | Assets is the Library: thread outputs as tiles, a tap opens the output. No bucket folder a project, no video, no detail column |
| What a worker says of itself | Processor, memory, disk and graphics with their load; a description the coordinator reads; free labels; the AI sign-ins found on it | Built on the broker, the daemon and the web (2026-12-06) (the sign-ins found on a worker too: `Machine.sign_ins`, where Claude Code's reads "not known" unless a token, a key or its credentials file is there, because it may keep its sign-in in the system's keychain) except: processor load on Windows; graphics other than a Mac's own or an NVIDIA card; and the Apple apps, which show the sign-ins (a "Signed in" group on a machine's page) and none of the rest |
| Connections | A connection is an outside system: a description and a group of values, with where it may be used | Built on the broker and the web (2026-12-06): Connection is the first type, with "What it is for" and rows of variable and value, and its page edits them. Env vars, SSH keys and logins stay one value each. The Apple apps show a connection's description and variables but cannot add or edit one |
| AI sign-ins only on the worker | The broker stores no Claude or Codex credential and only monitors usage; a meter names the workers it is signed in on | Built (2026-12-06): no shared sign-ins and no model key in the vault ([infrastructure/harnesses.md](../product/infrastructure/harnesses.md#sign-ins-and-limits)). Usage lists each agent with the workers it is signed in on; a meter itself is per agent and kind, not per worker. Left: [Sign-ins on each worker](#sign-ins-on-each-worker-real-model-lists-contract-17-2026-12-06) |

## The web app as the Mac's window (2026-12-07)

The web app draws the Mac app's window at 700 px and wider ([apps.md](../product/apps.md#web-app)). Where it differs:

| Gap | The Mac | The web |
| --- | --- | --- |
| Window chrome | The system's title bar and traffic lights, Liquid Glass | No title bar of its own (the browser's); glass is a translucent fill with a blur |
| Project rows | Right-click and hold menus: Pin, Mute, Archive, Mascot | Rows open the chat only; nothing pins, mutes or archives a project |
| The Overview's plus | Pushes an empty thread page | Only Schedules has a plus |
| Picture in picture | A tile when you leave a thread with its screen open | None: the screen closes with the thread |
| Text size | The app's Text size setting scales the chat | The browser's zoom only |
| Message actions | Reactions, reply, forward, edit and delete from the hold menu | None ([Short answers and message actions](#short-answers-and-message-actions-contract-19-2026-11-27-broker-built)) |

## Memory and project files

| Gap | Design | Built |
| --- | --- | --- |
| Files panel in the apps | The iPhone's Files panel (approved design) and the web app's Library list the folder | The iPhone is built (Files panel, viewer, search, composer uploads, file cards); the web app lists the folder in the Overview's Files tab, read only: no viewer, search, upload, versions or trash, and its Library still lists thread outputs. Memory shows Rules, Commitments and Knowledge as the three files the broker renders, without "Recently changed" (memory has no per-entry files) |
| Thumbnails for documents | PDFs and videos get a first-page or first-frame thumbnail | Images only (PNG, GIF, JPEG) |

## Protocol and clients

| Gap | Design | Built |
| --- | --- | --- |
| Appearance beyond the iPhone and web checks | Dark and light on every surface, checked in pictures; the accent everywhere at once (design system 57, mac-spec v1.2) | iPhone and web are tested in both modes ([colors](../product/design/design_system/02_colors_and_typography.md#color-system)). The Mac app compiles with the same colors but has no pictures in light yet (`mac_pictures.py` takes dark only). Widgets read the accent when their timeline next reloads, not at the moment it is changed |
| Idempotency keys | Requests with side effects carry `idem` | The broker never reads `Request.idem` |
| `Subscribe.detail` | `full` or `summary` | Not read; every subscription gets full detail |
| The desktop's broker | The Windows and Linux desktop app connects to the broker you choose | The desktop runs the wasm build, which connects to its own origin, so it has no way to pick a broker yet; the Tauri shell exposes only `core_version` |
| Daemon spool | The package doc says events are buffered on disk | In memory (the type's comment is right: a daemon restart ends the harness anyway) |
| SuperGrok login for OpenCode | Subscription login | Not built; Grok models use the xAI key |
| Coordinator host sign-in rows | Device sign-in for coordinator hosts | Only OpenCode's ChatGPT sign-in for the coordinator |
| Apple apps: VoiceOver labels | Every image that carries meaning has a spoken label, decorative ones are hidden, and every tappable view says it is a button | Not checked: SwiftLint's `accessibility_label_for_image` and `accessibility_trait_for_button` are off, with 109 findings waiting for labels chosen by hand (`apps/apple/.swiftlint.yml`) |
| `shared_get` / `shared_put` agent tools | Shared key-value between sessions (architecture page) | Not built |
| iPhone design system: ETAs | Running covers and the plan show when work lands ("2 running · 10:11"), with ETAs per step | The broker has no estimate; covers show the running count and the time column shows only when each step was done |
| iPhone design system: machine frame | Machine tiles show the last frame | Machines carry no last frame; idle tiles show the name's mark and "Idle · 2h" |

## The Mac app (mac-spec v1.1, designed 2026-11-28)

| Area | Designed | Built |
| --- | --- | --- |
| Window chrome | The system's split view, unified toolbar and inspector as drawn (mac-spec v1.1, System window chrome); the boards still show inset panels until they are redrawn | Built that way; whether the system's sidebar is an inset glass panel or flush on macOS 27 is still being checked in pictures |
| Live screen | The screen in its own window; picture in picture is that window made small and floating; Escape closes the live frame before the pane | Built as two windows (the screen, and a floating tile); Escape closes the pane first, and the thread's menu has no Open in New Window |
| Search | Command K palette over the window: Projects, Threads, Messages, Files; a message opens its chat scrolled to it | Built; a message opens its project's chat, not scrolled to the message |
| Right-click menu | The system menu with reactions, Reply, Forward, Copy, Edit, Delete | Press and hold opens the iPhone's hold menu |
| Menu bar and Dock | Mochi in the menu bar with what needs you; the Dock badge is the needs-you count | Built and compiled; not yet seen in a picture (the picture run opens no menus) |
| Sheets | Sign in 468 wide and New Project 576 wide, centered, radius 32 | New Project is 576 wide and up to 810 tall with the system's corners; the others are the iPhone's sheets at 0.9 with the system's sheet size and buttons |
| Settings | A 558 scene with the account, Text size, Questions, Updates, Sign Out | Built from the Account sheet's page with only the board's rows. General and Advanced have no place on the Mac yet |
| Add a Machine | The sign-in sheet, 468 wide, the iPhone's two steps at 0.9 (component 52) | Built and compiled; not yet seen in a picture, so not reviewed |
| Keyboard and drag | Command N new thread, Command F find in chat, number keys answer, Up edits; files drag in and out | Return sends, Shift Return adds a line, Escape closes the pane |
