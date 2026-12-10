# Docs match the code

> Status, 2026-12-10: Finished. Every finding below is fixed in the pages it names, the three tool descriptions and
> two package comments in code, every request named in `protocol.md` (checked by `mise run docs`), every task in its
> folder's AGENTS.md.
> Scope: `docs/product/`, `docs/engineering/`, AGENTS.md files, agent tool descriptions; no contract change beyond
> wording; no migration.

| Doc | What it holds |
| --- | --- |
| This README | Every finding and its fix |

## Why

`docs/product/` and `docs/engineering/` are meant to be always current. An audit of the code at `4c9148ea` found pages
that say less than the code does, more than it does, or something else; and rows in
[gaps.md](../../../engineering/gaps.md) that have closed or changed. None of it needs new code except three tool
descriptions an agent reads, so the whole project is one or two pull requests of edits.

## Findings

### gaps.md rows that closed or changed

| # | Row | What is true now | Evidence at `4c9148ea` |
| --- | --- | --- | --- |
| G1 | Touch control on iPhone | Closed: tap, drag, two-finger scroll, trackpad mode, key bar, paste, hand back in the background | `apps/apple/App/Sources/Features/Desktops/ControlSurface.swift`, `KeyBar.swift:35`, `ControlScreen.swift:86-92` |
| G2 | Mac right-click menu | Closed: the system context menu with reactions, Reply, Copy, Forward, Edit, Delete | `apps/apple/App/Sources/Feed/Actions/MessageMenu.swift:24,35-81` |
| G3 | Sign-ins on the coordinator machine; Grants for other secrets | Both say built or replaced; remove | gaps.md itself |
| G4 | Everything through the relay | The relay carries whole app requests (`RelayCall.request`), not only `host_info` | `proto/protocol/v1/machines.proto:184`, `broker/internal/gateway/relay/relay.go:85` |
| G5 | SuperGrok login for OpenCode | A Grok subscription signs in through Grok Build; only OpenCode lacks it | `worker/daemon/logins/device.go:117-122` |
| G6 | `shared_get` / `shared_put` | No design names them any more; remove | |
| G7 | Durable state in `.zeus/`; No special tools | Schedules are YAML files in `.zeus/schedules/`, read back from git; policy is still a setting row | `project/schedules/files.go:18-23,119-208`, `project/inbox/rules.go:21,54` |
| G8 | The repository on your git host | The GitHub App also commits memory entries and schedule files | `project/memory/write.go:190`, `project/schedules/files.go:155` |
| G9 | Memory and project files | Memory has per-entry files now; only the project folder renders three | `project/memory/files.go:24` |
| G10 | Live thread cards | Built on the Mac too; `Thread.desktop` is not on the wire | `proto/protocol/v1/common.proto:100-143` |
| G11 | Rows in the apps | Pin, Mute and Archive are on the Mac sidebar too | `apps/apple/App/Sources/App/Mac/MacSidebar.swift:159-168` |
| G12 | Keyboard and drag (Mac) | Command N, Shift N, K, 1 to 4, Option I and Command Return are built | `apps/apple/App/Sources/App/App.swift:120-137` |
| G13 | Files from before | `homes/claude-code` is still read on purpose, to carry old sessions | `worker/daemon/runner/login.go:129` |

### Product pages

| # | Page | Says | Code | Evidence |
| --- | --- | --- | --- | --- |
| P1 | `infrastructure/identity.md:146-147` | The relay carries only `host_info` | Also every relayed app request | as G4 |
| P2 | `agents/coordinator.md`, Tools | `forward_message` and `react` missing from the table; `memory_search` takes `kind` | Both exist; it takes `kinds`, `subject`, `limit`; `memory_supersede` takes `reason` | `worker/daemon/coordinator/tools.go:53-60,106-110,136` |
| P3 | Coordinator tool text | `memory_search` "includes workspace entries"; `fleet` returns "role, online, busy" | Memory is the project's only; `fleet` returns OS, apps, activity, description, labels, hardware | `worker/daemon/coordinator/tools.go:106`, `project/chat/tools.go:180-200` |
| P4 | `open_pull_request` tool text | Base defaults to the default branch | The integration branch | `worker/daemon/mcp/tools.go:36`, `project/forge/forge.go:197-201` |
| P5 | `agents/approvals.md:93-94` | `needs_you` only when a turn ended with a question open | Also while a policy confirmation waits | `project/inbox/approvals.go:207,255` |
| P6 | `agents/approvals.md` | Lists some installers, publishers and blocked commands | `ask_installs` also asks for `sudo`; more publishers (pnpm, yarn, podman, gem, uv, poetry, flit, dotnet nuget); `rm -rf /*`, `git push -f*`, `metadata.goog` blocked; saved rules can be listed and deleted (`rule.list`, `rule.delete`); a pair card expires after 15 minutes | `project/policy/policy.go:109,115,121,183-185`, `project/inbox/rules.go`, `approvals.go:409` |
| P7 | `agents/schedules.md` | Nothing on files | Schedules are YAML in `.zeus/schedules/`; a legacy `pending_approval` state remains; `schedule.set`, `act`, `history` unnamed | `project/schedules/files.go`, `schedules.go:255-263,321-347` |
| P8 | `agents/threads.md`, `communication.md` | | `sessions_list`'s states (working, blocked, idle, done, failed) and how they map from thread states | `project/sessions/sessions.go:84-95` |
| P9 | `infrastructure/run-a-broker.md` | Flag table | Leaves out `-question-wait`, `-hand-back`, `-workspaces`, `-version`; `-tls`, `-https`, `-acme-*` only in prose; standby and backup stop with `-records-on-host=false` | `broker/cmd/broker/main.go`, `broker/internal/server/server.go:370-375` |
| P10 | `infrastructure/workers.md` | Daemon flags | Leaves out `-egress-roots`, `-sock`, `-computer` | `worker/daemon/cmd/daemon/main.go:84,87-88` |
| P11 | `infrastructure/storage.md` | CA 10 years | Leaves out the 1-year listener certificate | `broker/pkg/pairing/ca.go:158` |
| P12 | `design_system/03_layout_and_elements.md:7`, `apps.md:219` | Web under 700 px has the iPhone's four tabs | Projects, Inbox, Library, Search | `apps/pwa/app/src/app/App.tsx:343-349` |
| P13 | `interaction-contract.md:133` | Mac toolbar tabs Chat, Threads, Schedules, Library | Those are the iPad's ProjectTabs and the Mac's Go menu | `apps/apple/App/Sources/App/App.swift:128-131` |
| P14 | `interaction-contract.md:105` | Onboarding steps | Leaves out New Project (all) and Welcome, Passkey (web) | `apps/apple/App/Sources/Features/Onboarding/OnboardingScreens.swift:14-25`, `apps/pwa/app/src/app/App.tsx:119,144,207` |
| P15 | `interaction-contract.md:94` | "Settings > Machines" for `computer.joined` | Machines is its own place | |
| P16 | `design_system/06_interaction_and_states.md:33,101` | "Not sent · Tap to retry" | "Not sent · Retry" (`apps.md:379` is right) | `apps/apple/App/Sources/Features/Chat/ChatScreen.swift:187-193` |
| P17 | `apps.md:202` | Web feature folders | Leaves out `files` and `git` | `apps/pwa/app/src/features/` |
| P18 | `apps.md:216` | Web Settings is the Mac's Settings window | The web has General, Usage, Advanced; the Mac none | `apps/pwa/app/src/features/settings/SettingsList.tsx:118-132` |
| P19 | Undocumented requests | | `thread.get`, `output.list`, `usage.list`, `approval.list`, `credential.revoke`, `agent.set`, `agent.delete`, `node.calls`, `editor.close`, `device.unregister` | `proto/protocol/v1/` |
| P20 | `worker/daemon/utils/keystore/doc.go:1`, `utils/spool/doc.go:1` | OS keystore; spool on disk | A file; in memory | |

### Engineering pages

| # | Page | Says | Repo | Evidence |
| --- | --- | --- | --- | --- |
| E1 | `development.md:238-239` | Tags `server-v*` for broker and daemon; the daemon is versioned with the server | The daemon is its own component, `daemon-v*`; `worker/AGENTS.md` agrees with the repo | `.github/release-please/config.json`, `release.yml:22-24` |
| E2 | `development.md:31` | CI fails on any generated drift | `gen:verify` does not diff `Tokens.gen.swift` or `CoreFFI/gen` | `mise.toml:121` |
| E3 | `development.md:224-234` | `apps/shared/`, `apps/pwa/` touch the desktop lane | No `ci.yml` job reads the desktop lane; `desktop.yml` runs only on `apps/pwa/desktop/**` | `.github/workflows/ci.yml:52`, `desktop.yml:6-12` |
| E4 | `apple-runner.md:40-48` | Inputs | Leaves out `lint`; `apple.yml`'s `workflow_call` is unused and unnamed | `.github/workflows/apple.yml:34-38` |
| E5 | `e2e/README.md` | A `web/` folder | The Playwright suite is `apps/pwa/e2e` | |
| E6 | Root `AGENTS.md` | Each top folder has an AGENTS.md; the tools list | None in `e2e/`, `tools/`, `docs/`; `tools/gen-icons`, `tools/testkit` unlisted | |
| E7 | `development.md:19,70,224` | `mise run gen` is proto, tokens, contracts; `-run 'TestCapability\|TestMoves'`; affected table | It also makes the Swift bindings; no `TestMoves*`; `compose.yaml` maps to go and e2e | `tools/affected/affected.sh` |
| E8 | `development.md:8` | mise pins every tool | `gitleaks` for the snapshot is not pinned | `tools/publish/snapshot.sh:46-49` |
| E9 | `structure.md` | Top-level folders | The check also allows `contract`, which does not exist | `tools/structure/check.mjs:35` |
| E10 | No page | | Tasks `//shared:migrate`, `//*:props`, `//*:compile`, `//broker:build`, `//worker/daemon:build`, `//worker/daemon:release:check`, `//apps/apple:core`, `//apps/landing:{dev,build}`, `//apps/pwa/app:{dev,build}`, `//apps/pwa/desktop:build`, `//tools:install`, `//apps/pwa:install` | `mise.toml` files |

## What stays

Every page's structure; the gaps that are still open stay in gaps.md under the project that closes them.

## Design

Each page now says what the code does; where the code is wrong rather than the page (P3, P4, P20), the
string or comment in the code was fixed, with a test that reads the tool texts (`TestToolTextsDescribeWhatTheBrokerDoes`,
`TestOpenPullRequestNamesTheIntegrationBranchAsItsBase`). Where a finding is a product choice (P12, P13, P18), the
page follows the code and the choice goes to [web-catches-up](../../web-catches-up/README.md) or
[apple-apps-finish](../../apple-apps-finish/README.md).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | P19: name every request in a doc | Yes, in `protocol.md`; only the ones a person meets | Every request in one table in `protocol.md` | 70%: a table checked against `proto/` can be kept current by a test | One table, checked by `mise run docs` | The owner, 2026-12-10 |
| D2 | E10: name every task | In each folder's AGENTS.md; only the ones a person runs | Each folder's AGENTS.md | 75%: that is where the commands already live | Each folder's AGENTS.md, and one for `e2e/`, `tools/`, `docs/` | The owner, 2026-12-10 |
| D3 | P12, P13: the web's narrow tab bar and the project pages | Describe the code; keep the design | Describe the code | 70%: the choice stays open in web-catches-up D1 and apple-apps-finish D1 | Describe the code | The owner, 2026-12-10 |
| D4 | P18: web Settings | Describe the web as built; the Mac is the design | Describe the web | 70%: the choice stays open in web-catches-up D3 | Describe the web | The owner, 2026-12-10 |

## Out of scope

Anything that needs new behavior; that is in the project that owns the gap.
