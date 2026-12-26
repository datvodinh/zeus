# Guided onboarding

> Status, 2026-12-14: In execution. Spec, prototypes and plan approved by the owner (G.1 to G.3). Built on web and
> the broker: P1 (configure, doctor's first-run list, setup-link, `--smtp`), P2 (the passkey claim, Welcome, the
> passkey step, email only with mail, the owner link), P3 (pairing that shows its progress, the fingerprint and
> Approve with Passkey on the card), P4 on web (Getting started) and P5 (the GitHub App from configure). Written for
> Apple but not built here (no Xcode): P3.6, P3.7's Apple half, P4.3. On the server at `22e9db79`
> (2026-12-14), claimed by the owner (R.1). Open: spikes S1 to S3, the real runs T.1, T.2 and T.4, the Apple tests,
> the current-state pages (F.1 to F.3), and the deployment checks R.2 to R.8. The pages of this flow were drawn anew in
> [new-look](../finished/new-look/README.md) (2026-12-24), on Apple too: the steps are the same, the words and the names of the
> tests are those of [apps.md](../../product/apps.md).
> Scope: `deploy/` (configure, doctor, setup-link), `broker/` (passkey claim, pairing state, first-run report, GitHub
> App manifest flow), the web and Apple apps (Welcome, the passkey step, the pairing card, Getting started); contract
> change: yes (`SetupCode` pairing state, v1.62; two OpenAPI routes); migration: none, or one additive column.
> Plan: [plan.md](plan.md). State: [coding](coding-checklist.md), [tests](test-checklist.md),
> [deployment](deployment-checklist.md).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| [plan.md](plan.md) | Constraints, spikes, phases, the test design and the release plan |
| [coding-checklist.md](coding-checklist.md) | Build state and the stage gates |
| [test-checklist.md](test-checklist.md) | Test state |
| [deployment-checklist.md](deployment-checklist.md) | Deploy state |
| [research.md](research.md) | Rybbit's first run, and what we take from it |
| [prototype/first-run.html](prototype/first-run.html) | The app's first run: Welcome, the passkey claim, onboarding's progress, Getting started, pairing in each state and failure; approved by the owner, 2026-12-10 |
| [prototype/flow.html](prototype/flow.html) | The whole first run as one walkthrough, with D9 (no email sign-in without a mail server, `owner-link` for a lost passkey) |
| [prototype/configure.html](prototype/configure.html) | The end of `configure` and doctor's first-run list; approved by the owner, 2026-12-10 |
| [prototype/proto.css](prototype/proto.css) | The prototypes' layout; colors come from the app's tokens only |

## Why

Two people meet the product before it does anything for them. One is the operator who stands up a broker
([run a broker](../../product/infrastructure/run-a-broker.md)): stack, domain, first owner, first sign-in, first
project. The other is that owner adding each worker
([onboarding a worker](../../product/infrastructure/onboarding.md)): a one-use code, a command run on another
computer, an approval card. Both journeys work, and both are where an open-source user decides whether to keep going.
The first user is a small dev team ([model.md](../../product/model.md#who-it-is-for)) trying it themselves, with no one
to ask.

The goal is a first run that reaches **a paired worker and a first project, with the owner knowing what to do next**,
in fewer steps and with every step saying what is happening, what went wrong and what to do about it. Open-source
products with a good first run, Rybbit among them, are the bar: one setup command, a visible checklist, a waiting
state that turns green by itself when the install works.

The security design stays as it is ([security.md](../../product/infrastructure/security.md),
[identity.md](../../product/infrastructure/identity.md)): passkeys, a one-use setup code that pins the broker's CA,
the owner's approval of every computer, mTLS. A step this project removes is one the person never needed to see,
never a check.

## Findings

Evidence at `249aca35`. Three sources: the code (below), an audit of the live web app at zeus.thinkmay.net
([The live first run](#the-live-first-run)), and Rybbit's first run ([research.md](research.md)).

### The journeys today

```mermaid
flowchart LR
  subgraph Operator["Operator, on the server"]
    c[mise run configure] --> d[doctor]
    d --> link["setup link in the log"]
    c -. separate, needs goreleaser .-> dl[mise run downloads]
  end
  subgraph Owner["Owner, in the app"]
    link --> w[Welcome] --> s["Sign in: email code (outbox file without SMTP)"]
    s --> cn["Connect: GitHub row"] --> p["Pair a computer"] --> np["New Project: host + repository"] --> chat[Project chat]
  end
  subgraph Computer["New computer"]
    p -. copy command .-> i[install.sh] --> pr["daemon pair: waits for approval"]
    pr -. card .-> p
  end
```

### Broker: operator to first sign-in

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| B1 | `configure` asks at most three things (localhost or a domain, the name, an email for Let's Encrypt), writes `.env` and `volumes/`, starts the stack, runs doctor and prints the setup link from the log | `deploy/scripts/configure.sh:47-75,137-146` | A good base: one command to a running stack |
| B2 | `configure` builds no daemon downloads; that is `VERSION=… mise run downloads`, which needs goreleaser. Without it `install.sh` gets a 404 while the app waits | `mise.toml:65-67`, `worker/daemon/mise.toml:38-51`, `broker/pkg/fleet/install.go:92-105`, [run-a-broker.md](../../product/infrastructure/run-a-broker.md) ("optional until you pair one") | The first worker fails in the terminal, with nothing in the app |
| B3 | A fresh stack has no SMTP: the first email sign-in code goes to `<data>/mail-outbox.jsonl` on the server. `configure` does not offer SMTP, GitHub or Apple sign-in, or the GitHub App; those go into OpenBao by hand with a root token and a restart | `broker/pkg/auth/email.go:34-68`, [identity.md](../../product/infrastructure/identity.md), [run-a-broker.md](../../product/infrastructure/run-a-broker.md) | The owner's first sign-in means reading a JSON file on the server; the first project needs the GitHub App nobody set up |
| B4 | doctor checks tools, `.env`, the seal key, services and health; not downloads, SMTP, the GitHub App, or whether the workspace has been claimed | `deploy/scripts/doctor.sh:1-63` | "All green" while the first pairing and the first project cannot work |
| B5 | After `configure` an operator on a server still has about seven steps across the page (downloads, open the link, sign in, register a passkey, copy the seal key off, move `init.json`), plus GitHub, SMTP or Apple | [run-a-broker.md](../../product/infrastructure/run-a-broker.md) (The stack, On a server) | No single list says what is done and what is left |
| B6 | The workspace is claimed with the setup token (`#setup=` link) by any first factor; without it sign-up is refused with "open the setup link the broker printed" | `broker/internal/gateway/workspaces/host.go:88-92,145-179`, `broker/pkg/auth/auth.go:240-268` | Secure and simple; the link only lives in a log line |

### App onboarding

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| A1 | Web steps: Welcome (a new broker only), Sign in, Connect, Pair a Computer, New Project; done means `onboarded` set once a project is created | `apps/pwa/app/src/app/App.tsx:106-218` | Matches the contract's order ([interaction-contract.md](../../product/interaction-contract.md)) |
| A2 | Registering a passkey is not a step: the passkey screen appears only as a second factor once one exists; adding one is in Settings > Accounts. Step-up counts as met until a passkey exists | `apps/pwa/app/src/features/settings/Accounts.tsx:46-55`, `App.tsx:122`, [identity.md](../../product/infrastructure/identity.md) | The owner can run with email codes only, and every step-up passes, until they find Settings. The contract says onboarding "asks for a passkey when you have none" |
| A3 | Pair has a Skip, but New Project cannot be created without a coordinator host and a repository, and its host row's Add closes the sheet back to Pair | `apps/pwa/app/src/features/onboarding/PairScreen.tsx:29`, `NewProjectSheet.tsx:36,101,121`, `App.tsx:215` | Skip leads to a dead end: no way to finish onboarding without a worker and the GitHub App |
| A4 | Onboarding shows no progress: no step count, no checklist, nothing that says what is left once you leave it | `App.tsx:208-218` | The owner does not know where they are or how far is left |
| A5 | macOS has no onboarding at all; iOS has Connect, Pair, New Project | `apps/apple/App/Sources/App/Root.swift:70-74`, `Features/Onboarding/OnboardingScreens.swift:6-40` | A Mac user lands in an empty app |

### Worker pairing

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| W1 | The app shows "Waiting for your computer" until a pending machine appears after the key proof. The download, the join and every failure are shown only in the terminal: code wrong, used or expired; CA mismatch; broker unreachable; download 404; denied; "no approval in time" | `apps/pwa/app/src/components/machines/PairStatus.tsx`, `broker/pkg/fleet/pair.go:47-142`, `worker/daemon/pair.go:22-84` | A failed install leaves the sheet waiting for ever; the owner has to look at another computer's terminal to learn why |
| W2 | The setup code renews itself silently when it expires (checked every 15 s) | `apps/pwa/app/src/hooks/usePairCode.ts:6-38` | A command copied a while ago fails with "wrong, used or expired" while the app shows a new code |
| W3 | A pairing that timed out leaves a `pending` machine that Pair later offers to approve | `PairScreen.tsx:17`, `shared/db/queries/machines.sql:7-9` | A stale card, approved for a computer no longer waiting |
| W4 | The install script registers no service and does not check the download (owned elsewhere, see below) | `broker/pkg/fleet/install.go:41-74` | Not this project's |
| W5 | The approve card shows name, OS and role, no fingerprint (owned by security-hardening) | `project/inbox/approvals.go:405-418` | Not this project's |

### Already owned by other projects

This project does not redo these; it shows their results in the first run.

| What | Owner |
| --- | --- |
| Daemon as a user service, `--service`, the Finish setup list (`Machine.setup`) on a computer's page and at the end of the install script | [operations-and-release](../finished/operations-and-release/README.md) H1, H13, D4 |
| Checked first download, the fingerprint on the pairing card and in the terminal, step-up to approve a computer | [security-hardening](../security-hardening/README.md) H1 to H4 |
| Onboarding's GitHub row shows the GitHub App only and stores no `github_token` | [contract-leftovers](../finished/contract-leftovers/README.md) H7, D10 |
| The sandbox sidecar at install | [gaps.md](../../engineering/gaps.md), Desktops by default |

### Security invariants this project keeps

From [identity.md](../../product/infrastructure/identity.md) and [security.md](../../product/infrastructure/security.md):
the workspace is claimed only with the setup token, and there is no open sign-up; email codes are six digits for 10
minutes and the endpoint answers the same for a known or unknown address; once a passkey exists a first factor opens
only a partial session; a setup code is eight characters, stored hashed, one use, 10 minutes; its `#fingerprint` pins
the workspace CA; the computer proves its key at pairing and at every connect; every new computer needs the owner's
approval and a pairing can never be always-allowed; daemon to broker is mutual TLS 1.3 with no terminating proxy.

### The live first run

Walked in Chrome on 2026-12-10 as a visitor with no session. No form was submitted.

| # | Finding | Evidence | Effect |
| --- | --- | --- | --- |
| L1 | The deployed broker has no owner: `GET /v1/auth/state` answers `{"providers":{"apple":false,"email":true,"github":false},"setup":true,"signedIn":false}`, so every visitor gets the Welcome screen of a new broker | zeus.thinkmay.net, 2026-12-10 | The first screen anyone sees is a claim flow they cannot finish; the claim waits on the setup link in the server's log |
| L2 | Welcome is the mascot, "Welcome to Zeus" and Continue: nothing says what the product is, that this broker is waiting to be claimed, or that claiming needs the setup link | Welcome screen | A new owner does not know they need the link; anyone else does not know they are in the wrong place |
| L3 | Sign In is an email field and Continue with Email; no passkey, no GitHub or Apple (not configured), no word about the setup link. A visitor without the link learns it only from the refusal after submitting | Sign In screen | The claim path and the "not yours" path look the same |
| L4 | No console errors on the two screens; the layout did not change when the window was narrowed, so the phone width is unchecked | Console, window resize | Nothing broken; phone width owed |

The rest (onboarding after the claim, Add a Machine, the Inbox, New Project) is behind the claim and was not walked:
claiming the production workspace would make the auditor its owner. It is walked on a fresh local stack
(`mise run configure`) at the prototype stage, with the same screens checked at phone width.

### What Rybbit does

From [research.md](research.md): one setup command, a stepper whose steps become ticks, a first screen that asks for
one thing, and a waiting card that updates by itself and turns in place into three ticks and one button. Its first
account becomes the admin with sign-up left open, which this project does not take.

## What stays

- Every invariant in [Security invariants this project keeps](#security-invariants-this-project-keeps). No check is
  removed or made optional to save a step.
- The order of onboarding in the contract: sign in, Connect, pair a computer, New Project, the project's chat.
- `configure` as the one command for the stack, its "never overwrite a value" rule, and the stack's parts.
- Everything owned by the projects in [Already owned by other projects](#already-owned-by-other-projects); this
  project shows their results, it does not build them.

## Design

A first run has one goal, **a paired worker and a first project**, and one list that says how far along it is. The
same list is shown in three places: at the end of `configure` and in doctor for the operator, and in the app for the
owner.

```mermaid
flowchart LR
  a["Stack up<br/>(configure)"] --> b["Workspace claimed<br/>(setup link)"]
  b --> c["Passkey registered"]
  c --> d["A computer paired<br/>and approved"]
  d --> e["GitHub App<br/>installed"]
  e --> f["First project"]
```

### 1. The operator's first run

- `configure` builds or fetches the daemon downloads for the stack's version as part of starting it, so the first
  install command works (B2). A stack with no downloads says so in doctor and in the app's Add a Machine sheet,
  instead of failing in a terminal.
- `configure` ends with the first-run list: what is done, what is next, the setup link. `mise run doctor` prints
  the same list, with new checks: downloads present, workspace claimed, a passkey registered, the GitHub App set,
  mail set or not (B4, B5).
- The setup link can be printed again (`mise run setup-link`) instead of searched for in the log (B6).
- Mail: `configure --smtp` sets it; until then doctor says sign-in codes go to the outbox file.
- The GitHub App: `configure --github-app` creates it with GitHub's manifest flow (one link, one Create press on
  GitHub) instead of a root token and `bao kv patch` (B3) (D3). Built in P5 as follows:
  - **Who starts it.** `broker -cmd github-app`, run by `configure` in the broker's container, makes a one-use state
    (32 random bytes) and prints the link `/v1/github/app/new?state=…`. The data folder keeps only the state's
    SHA-256 and its expiry (10 minutes), with the organization and the App's name. The link's page posts the
    manifest to GitHub; GitHub sends the browser back to `/v1/github/app/callback` with a code and the state. The
    callback refuses a missing, wrong, used or expired state (403) and anything once the broker has an App (409); a
    good one is used up there and its code handed to the waiting command through a 0600 file. Neither route needs a
    session: the state, which only someone on the server has, is the proof.
  - **Where the key goes: the operator's side, not the broker's.** The command (not the broker serving requests)
    exchanges the code (`POST /app-manifests/{code}/conversions`) and writes only the private key, to
    `github-app.pem` in the data folder (0600, the stack's user); it prints the App's id and slug, never the key.
    `configure` moves the key to `volumes/broker/secrets/github-app.pem`, puts `BROKER_GITHUB_APP_ID` and
    `BROKER_GITHUB_APP_KEY_FILE=/secrets/github-app.pem` into `secret/broker` with `secret.sh` (the root token, as
    `--smtp` does) and restarts the broker. Why: the broker's AppRole may only read `secret/data/broker`
    (`deploy/openbao/bootstrap.sh`), and writing the App there from the broker would give a process that faces the
    internet a write to its own secrets; a PEM key also cannot be one line of the Agent's env file, and
    `github.Load` already reads a key file at start, as every other `*_KEY_FILE` does. The cost is the restart
    `secret.sh` does, which `configure` runs, so nothing is left to do by hand.
  - **What is dropped.** The answer's client secret and webhook secret are not kept: the broker signs no one in
    with the App ([contract-leftovers](../finished/contract-leftovers/README.md) H7 removes the token connect) and the App's
    webhook is off. Both can be made again on GitHub if that changes.
  - **The manifest.** Private, no webhook (`hook_attributes.active` false), `redirect_url` the callback, `url` the
    public URL; permissions Contents and Pull requests write, Administration write, Checks, Commit statuses and
    Metadata read. Administration is wider than GitHub's "Repository creation" permission, but an installation
    token (how `broker/pkg/github` makes a repository) cannot ask for the narrower one: its `permissions` have no
    such key. S1 checks whether an App with only Repository creation can make one. The name is `--app-name`, or
    the product's name and the host; GitHub's page lets the operator change it. `--org` makes it in an
    organization, else in the operator's own account.
  - After it, the command prints the install link and says to choose "Only select repositories".

### 2. Claiming the workspace without the mail outbox

The broker already lets a passkey registration carrying the setup token create the owner
(`broker/pkg/auth/auth.go:240-268`). On a broker with no owner, the Welcome screen leads with **Create a passkey**;
email, GitHub and Apple stay as other ways. Welcome
says what the product is and that this broker is waiting for its owner, who claims it with the link `configure`
printed; a visitor without the link learns that before typing anything (L1 to L3). The owner's first factor is then a passkey, and the passkey step of
onboarding (A2) is already done (D1). Email sign-in is offered only on a broker with mail: without it the apps show
no email field, and a browser with no passkey support is told to use one that keeps the passkey on a phone. An owner
who loses their passkey runs `mise run owner-link` on the server and opens the one-use link it prints, which adds a
new passkey (B3) (D9).

### 3. A first-run checklist in the app

- Onboarding shows its steps and which are done (A4). After onboarding, until every item is done or the owner
  dismisses it, a **Getting started** list stays in the main column (web: the welcome page and Inbox) and the Inbox
  (Apple), with each item's one action (D4).
- An owner who claimed with email (on a broker with mail), GitHub or Apple registers a passkey as a required
  onboarding step (A2, D2). "Not on this device" shows the recovery codes and leaves a Getting started item until a
  passkey exists; a lost passkey later comes back with the owner link (D9).
- Skip on Pair leads to the list, not to a New Project that cannot be created. New Project, when a host or a
  repository is missing, says which and offers that step (A3).
- macOS gets the same onboarding as iPhone and iPad (A5).

### 4. Pairing that shows its progress

The broker knows each stage of a pairing: the code redeemed, the key proved, waiting for approval, approved, first
connection; and each failure: code used or expired, signature, denied, no approval in time. It reports them for the
setup code the app made, over the app socket, and the Add a Machine sheet and the Pair step show them as they happen
(W1), Rybbit's waiting card for a computer:

1. Waiting for your computer: the command per OS, how long the code has left, the CA fingerprint the command pins.
2. Your computer is joining: its name, OS, architecture.
3. Approve it: the card, with the machine fingerprint once [security-hardening](../security-hardening/README.md)
   ships it, and step-up.
4. Ready: the computer is online, its Finish setup list from
   [operations-and-release](../finished/operations-and-release/README.md), and one button to the next item.

A failure shows in the same card with what to do ("This code was used. Make a new one and run the new command").
What happens before the computer reaches the broker (the download, DNS, a wrong URL) cannot be seen by the broker;
the card says, after a minute with no contact, what to check and where the daemon's log is (D5).

- The code no longer renews silently (W2). The card counts down; at expiry it shows a new command and says the old
  one will not work (D6).
- A pending computer whose pairing ended (time-out, the command stopped) is shown as expired, not offered for
  approval, and its card is closed (W3).

### 5. Where people stop

The broker counts, locally, each first-run item's time from the claim and the step a first run was left at, and doctor
shows them to the operator (D8). Nothing leaves the broker.

### Contract

A pairing state on the setup code, pushed as a fleet event. Its shape is written into
`interaction-contract.md` and `proto/` in the plan.

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | How does the owner claim a new broker | Passkey first, others below; email first as today; passkey only | Passkey first; email, GitHub and Apple stay | 75%: the broker already accepts a passkey claim, and it removes the outbox file from the first run; changes if passkey sign-in on Linux desktops proves poor | Passkey first; email, GitHub and Apple stay below it | The owner, 2026-12-10 (took the recommendation) |
| D2 | Is registering a passkey a required onboarding step for an owner who claimed another way | Required; a checklist item; Settings only as today | A required step, with "Not on this device" leading to a recovery code and the checklist item | 60%: step-up passes for every action until a passkey exists, so a security gap; but a device without passkey support must still finish | Required onboarding step; "Not on this device" gives recovery codes and leaves a checklist item | The owner, 2026-12-10 (took the recommendation) |
| D3 | How is the GitHub App set up | `configure` with GitHub's manifest flow; a page in the app for the owner; by hand as today | `configure` offers the manifest flow; doctor and the checklist say when it is missing | 55%: the App belongs to whoever runs the broker; a spike must confirm the manifest flow's callback works on a localhost broker | `configure` offers GitHub's manifest flow; doctor and the checklist say when the App is missing; a spike on a localhost broker first | The owner, 2026-12-10 (took the recommendation) |
| D4 | Where does the checklist live after onboarding | Sidebar top on web and Inbox on Apple; a Settings page; only in onboarding | Sidebar and Inbox until done or dismissed | 70%: Rybbit has no lasting checklist, but our first run spans computers and minutes, not one snippet | The Inbox (Apple) until done or dismissed; on a desk a card in the main column, on the welcome page and over Inbox, never in the sidebar | The owner, 2026-12-10 (took the recommendation); 2026-12-20 moved it out of the web's sidebar |
| D5 | Does the install script tell the broker about stages before `daemon pair` (download started, failed) | Yes, a call tied to the setup code; no, the broker sees only `pair` | No: show a "no contact yet" hint after a minute | 65%: a call before pairing adds an endpoint that takes an unproven caller; the hint covers the common causes | No: the broker sees only `pair`; the card shows a "no contact yet" hint after a minute | The owner, 2026-12-10 (took the recommendation) |
| D6 | When a code expires while the sheet is open | A new code, shown as new; keep the code alive while the sheet is open; a button to make one | A new code, the old command marked as expired | 70%: keeps 10 minutes and one use as they are; changes if people copy the command and run it much later | A new code, shown as new; the old command is marked expired | The owner, 2026-12-10 (took the recommendation) |
| D7 | Does the Add a Machine sheet offer a "with a coding agent" tab (a prompt carrying the command) | Yes; no | No | 60%: it puts a setup code into a third party's context; the code is one use and short-lived, but the gain is small for a one-line command | No coding-agent tab | The owner, 2026-12-10 (took the recommendation) |
| D8 | Do we measure the first run (time from claim to first project, where people stop) | Counters on the broker, local only; nothing | Local counters, shown to the operator in doctor | 50%: useful to find where people stop; product telemetry leaving the broker is out, open source first | Local counters on the broker, shown to the operator in doctor; nothing leaves the broker | The owner, 2026-12-10 (took the recommendation) |
| D9 | Email sign-in without a mail server | Keep it, with the outbox file on the server; off, with an owner link for a lost passkey | Off; `mise run owner-link` for a lost passkey | 70%: most operators have no mail server, and a code read from a file on the server is no easier than a passkey; the owner link has the setup link's trust, the server | Email only when mail is set; `mise run owner-link` recovers a lost passkey | The owner, 2026-12-10 |

## Out of scope

- Everything in [Already owned by other projects](#already-owned-by-other-projects).
- Members and invites for a team ([team-workspaces](../team-workspaces/README.md)).
- A hosted, try-before-install version of the product.
- The landing page (`apps/landing`).

