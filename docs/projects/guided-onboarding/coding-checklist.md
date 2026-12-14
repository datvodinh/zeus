# Guided onboarding: coding checklist

Build tasks for [plan.md](plan.md), design in [README.md](README.md). Authoritative for build state. Tick each item
with its date and a note on what was done, or why its shape changed.

## Gates

- [x] G.1 Spec approved by the owner, 2026-12-10 (D1 to D8: the owner took every recommendation).
- [x] G.2 Prototypes `prototype/first-run.html` and `prototype/configure.html` approved by the owner on 2026-12-10.
- [x] G.3 Plan and checklists approved by the owner on 2026-12-10; every question answered.

## Spikes

- [ ] S1 GitHub App manifest flow on a localhost and a domain broker (before P5). 2026-12-10: not run; P5 was built
      against a stand-in GitHub, since nothing may be made on github.com without the owner. To run it: in a throwaway
      organization, on a local stack `mise run configure --github-app --org <org>`, open the link, press Create, then
      check `mise run doctor` shows the App and New Project lists its repositories; the same on a domain stack. Watch
      whether GitHub takes `http://localhost:8080` as `redirect_url` and as the inactive hook's URL, and whether an
      App with Repository creation instead of Administration can make a repository.
- [ ] S2 Passkey claim on each browser and the iPhone app (before P2).
- [ ] S3 The first run after the claim walked on a fresh local stack, desktop and phone width (before P2).
- [x] S4 Daemon downloads fetched from the release by `configure` (before P1). 2026-12-10: disproved, no release exists; `configure` builds them (plan.md, Spikes).

## P1: the operator's first run

Pull request:

- [x] P1.1 `configure` gets the daemon downloads for the stack's version (from the release, or `mise run downloads`
      when goreleaser is there); a stack without them says what to run. Tests: T.1. 2026-12-10: built with
      `mise run downloads` at `BROKER_VERSION` or `0.0.0-dev`; on failure it says the command.
- [x] P1.2 `broker firstrun`: claimed, passkeys, computers, GitHub App, projects, and the local counters (D8). Tests: T.5.
      2026-12-10: times come from the records' `created_at` (no counters of their own, no migration). `-cmd`, and an
      unknown command exits instead of starting a broker (found on an older image).
- [x] P1.3 The first-run list at the end of `configure` and in doctor, with the mail, downloads and GitHub App
      checks. Tests: T.2. 2026-12-10: doctor prints `broker -cmd firstrun`; `configure` ends on doctor and, on a
      domain, the two server steps.
- [x] P1.4 `mise run setup-link`, refused once claimed. Tests: T.3. 2026-12-10.
- [x] P1.5 `configure --smtp`, filling only empty values. Tests: T.4. 2026-12-10: `deploy/scripts/secret.sh` fills
      `secret/broker` keys with no value; the URL is asked without echo or read from `SMTP_URL`, passed on stdin.
- [x] P1.6 Docs: `run-a-broker.md` (The stack, On a server), `onboarding.md`. Tests: T.6. 2026-12-10, also
      `deploy/AGENTS.md`.

## P2: claiming and the passkey

Pull request:

- [x] P2.1 Welcome with the setup link: what the product is, Create a Passkey first (D1); web and Apple. Tests: T.7, T.8.
      2026-12-10: web `WelcomeScreen.tsx` (email, GitHub, Apple below; a browser without WebAuthn leads with email),
      the recovery codes after the claim (`RecoveryCodes.tsx`), Sign In with Passkey on a claimed broker (a passkey-only
      owner had no way in on the web); Apple `App/Welcome.swift`. The Apple claim is native only (gaps.md).
- [x] P2.2 Welcome without the link: "This Broker Has No Owner Yet", no sign-in field. Tests: T.8.
      2026-12-10: `NoOwnerScreen.tsx` and Apple `NoOwnerScreen`, with `mise run setup-link` and Copy; an OAuth refusal
      is shown there.
- [x] P2.3 Add a Passkey as a required onboarding step for an owner who claimed another way; Not on This Device shows
      recovery codes (D2). Tests: T.9, T.10.
      2026-12-10: recovery codes came only with a first passkey, so the broker gained `POST /v1/auth/recovery/new`
      (full session, no passkey, no unused codes; spec in `proto/openapi/app.yaml`) and `recoveryCodes` (unused) in
      `/v1/auth/state`; a first passkey after them keeps them. The step shows when `passkeys` and `recoveryCodes` are 0,
      so P4 reads "no passkey" from `passkeys == 0`. "Step N of 5" (`Onb.tsx` via the `OnbStep` context, Apple
      `OnboardingStep.swift`): sign in 1, passkey 2, Connect 3, Pair 4, New Project 5, keeping the contract's order
      (the prototype drew Pair as 3). Web and iPhone; the Mac has no onboarding until P4.
- [x] P2.4 Docs: `identity.md` (claiming), `interaction-contract.md` section 6, `apps.md`. Tests: T.11.
      2026-12-10: contract v1.61; `gaps.md` row for claiming without a passkey-capable device.
- [x] P2.5 Email only with mail (D9): `providers.email` is true only with SMTP or `-mail-outbox`
      (`BROKER_MAIL_OUTBOX=1`, compose and `.env.example`); email start and finish answer 404 without it; the web and
      Apple Welcome and Sign In hide email, and a browser with no passkeys is pointed at the phone's QR code or another
      browser. Tests: T.28, T.29. 2026-12-10: the e2e kit turns the outbox on; firstrun's mail line says email is off.
- [x] P2.6 The owner link (D9): `broker -cmd owner-link` (`mise run owner-link`) prints `#recover=<token>` once there
      is an owner; one use, 10 minutes, only its hash in `<data>/owner-recovery` (0600); `register/begin` takes
      `recoverToken`; web Add a New Passkey (`RecoverScreen.tsx`). Tests: T.30, T.31. 2026-12-10: no Apple screen
      (gaps.md); docs: `identity.md`, `run-a-broker.md`, `storage.md`, `apps.md`, contract v1.63.

## P3: pairing that shows its progress

Pull request:

- [x] P3.1 `proto/`: `SetupCode.state`, `failure`, the machine id, the `setup_code.updated` event; `mise run gen`;
      decide whether the state needs a column (additive migration if so). Tests: T.12, T.13.
      2026-12-10: `SetupCode` gains `id`, `state`, `failure`, `machine`, `machine_name`, `os`, `arch` (5 to 11);
      `StreamEvent.setup_code` (50, `SetupCodeChanged`) on the fleet stream, merged by `setup:<id>`. The state is a
      column: migration `00046_setup_code_pairing.sql` (`id`, `state`, `failure`; additive).
- [x] P3.2 Broker: record each stage and failure on the setup code in `broker/pkg/fleet` pairing; push it on the app
      socket; the daemon's errors unchanged. Tests: T.12, T.13, T.18.
      2026-12-10: `pairstate.go` (forward-only moves, compare-and-set in SQL), `progress.go`; online from the daemon's
      hello; a code that runs out unused reaches `failed/code_expired` in the housekeeping tick. The wait for approval
      is `min(15m, ApprovalTTL)`.
- [x] P3.3 Broker: a machine whose pairing ended is marked expired, its card resolved, and approving it refused (W3),
      with a property test. Tests: T.14.
      2026-12-10: `pairing_prop_test.go`; joining again with a new code makes it `pending` again. The core leaves
      `expired` computers out of the fleet.
- [x] P3.4 Web: the card's stages, failures and their actions on Add a Machine and the Pair step; the no-contact hint
      after a minute (D5). Tests: T.16, T.17.
      2026-12-10: `usePairing`, `PairCard`, `pairStage`; the sheet now stays open on "Is Ready" until Done. Against a
      broker before v1.62 (no code id) the card offers pending computers as before.
- [x] P3.5 Web: the code replaced only with the old command marked expired (W2, D6), with a property test. Tests: T.15.
      2026-12-10: `usePairCode.prop.test.ts` (fast-check, added to the catalog). The ten minutes count on the page's
      clock from when the code came, so a clock ahead of the broker's does not show 0 minutes.
- [ ] P3.6 Apple: the same card on iPhone, iPad and the Mac. Tests: T.19.
      2026-12-10: written (`PairProgress.swift`, `PairCode.swift`, `AddMachineSheet.swift`, `PairScreen.swift`), not
      built: this Mac has only the command line tools; swift format and `swiftc -parse` pass. Ticked when T.19 runs.
- [ ] P3.7 Show the machine fingerprint and Approve with Passkey when security-hardening's sections 2 and 3 are in.
      Tests: covered there. 2026-12-10: the place is left (`PairProgress` takes a `fingerprint`, web and Apple); not
      built, waiting on security-hardening. 2026-12-14: web built and tested (T.33): the approve step already had the
      fingerprint and the step-up (security-hardening P1.4, P1.5); now `usePairing` gives `PairProgress` the joined
      computer's fingerprint from the fleet, so it stays on the card through Approved and Is Ready, and Approve reads
      Approve with Passkey for an owner with a passkey (`useApprove().passkey` from the auth state's `passkeys`; with
      none, step-up passes and it keeps Approve and Add), on Add a Machine, the Pair step and a waiting computer's
      page. Apple written (`PairSteps` given `fingerprint` in `PairScreen.swift` and `AddMachineSheet.swift`,
      `pair-fingerprint`; `ApproveButtons.swift` from `authState.passkeys`), not built: this Mac has only the command
      line tools; swift format and `swiftc -parse` pass. Ticked when T.34 runs.
- [x] P3.8 Docs: `onboarding.md`, `identity.md` (machine identity), `interaction-contract.md` (Machines, v1.62),
      `gaps.md`. Tests: T.19. 2026-12-10: `mise run docs` 164 pages, 0 problems.

## P4: Getting started

Pull request:

- [x] P4.1 `features/getting-started` on web: five items, ticked as they happen, at the top of the sidebar until done
      or dismissed (D4). Tests: T.20. 2026-12-11 (a85dc88a): also at the head of Projects under 700 wide. No wire: the
      items read the auth state's `passkeys`, an approved computer in the fleet view, `repository.list`'s `app` (asked
      again when the socket comes back, as after the broker's restart) and the projects. Shape changed: dismissal and
      "seen complete" are kept in the browser (`localStorage` `gettingStarted`), since `Settings` is a typed message
      with no field for it and one would be a contract change; `gaps.md` row.
- [x] P4.2 Skip on Pair leads to Getting started; New Project names the missing host and repository and offers the
      step (A3). Tests: T.21. 2026-12-11 (a85dc88a): Skip on Pair, and a new Skip on onboarding's New Project, set
      `onboarded` and open the app. The Coordinator row says "No computer yet…" or that none can run a coordinator, with
      Pair a Computer; the Repository group gives `mise run configure --github-app` with Copy (`CommandBox`). Same
      words on Apple.
- [ ] P4.3 Apple: Getting started heads the Inbox; the Mac runs onboarding (A5). Tests: T.22. 2026-12-11 (a85dc88a):
      written, not built: `Features/GettingStarted/GettingStarted.swift` in `InboxScreen`, `OnboardingFlow` before
      `MacRoot` in `Root.swift`, `MacStepNav` for Back and Skip on the Mac's pinned pages, Skip finishing onboarding;
      the test launch clears `gettingStarted`. This Mac has only the command line tools: swift format and `swiftc
      -parse` pass, SwiftLint needs Xcode. Ticked when T.22 runs.
- [x] P4.4 Docs: `apps.md`, `interaction-contract.md` section 6. Tests: T.23, T.24. 2026-12-11 (a85dc88a): contract
      v1.64; `gaps.md` gains the per-device dismissal row (it had no Mac onboarding row to close). `mise run docs` 164
      pages, 0 problems.

## P5: the GitHub App from configure

Pull request:

- [x] P5.1 Broker: `GET /v1/github/app/new` and its callback, the App's id, key and webhook secret into OpenBao, used
      without a restart; OpenAPI spec in the same pull request. Tests: T.25, T.26, T.27. 2026-12-10: shape changed
      (README, Design 1): `broker/pkg/githubapp`, and the operator's `broker -cmd github-app` exchanges the code and
      writes the key to the data folder; the broker's AppRole stays read-only, so the id and key path go into OpenBao
      through `configure` and its restart. The webhook and client secrets are dropped. Spec in `proto/openapi/app.yaml`.
- [x] P5.2 `configure --github-app` (`--org`, `--app-name`). Tests: T.25. 2026-12-10: runs the command in the broker's
      container, moves the key to `volumes/broker/secrets/github-app.pem`, `secret.sh` for the id and key path. Not
      run on a real stack (S1).
- [x] P5.3 Docs: `run-a-broker.md` (GitHub), `git.md`. Tests: T.27. 2026-12-10, also `deploy/AGENTS.md`, `openapi.md`.

## Finish

- [ ] F.1 Current-state pages updated: `docs/product/infrastructure/onboarding.md`, `run-a-broker.md`, `identity.md`,
      `docs/product/apps.md`, `interaction-contract.md`.
- [ ] F.2 What is left open is named, and in `gaps.md` where it is a gap.
- [ ] F.3 Moved to `finished/`, row added.
