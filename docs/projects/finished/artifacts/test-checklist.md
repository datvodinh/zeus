# Artifacts: test checklist

The tests of [plan.md](plan.md)'s test design. Authoritative for test state: an item is ticked when it passes,
with the date and the commit.

## Phase 1

Passed 2026-12-16 at `49b024a6` unless it says otherwise: the Go modules' unit and integration tests, `e2e/go`
`artifacts`, the core's tests, the web app's tests and Playwright.

- [x] T1.1 A worker publishes a doc, and its next version (`TestAWorkerPublishesADocEveryAppShows`,
      `TestAThreadPublishesADocThenItsNextVersion`, `TestPublishSendsTheCheckedFolderAsTheNextVersion`,
      `TestANewArtifactTakesTheFirstFreeNameWithOrWithoutARepository`).
- [x] T1.2 A stale base and another thread's artifact are refused, and the limits hold
      (`TestTheIntakeRefusesWithWhatToDoNext`, `TestAnArtifactTakesAtMostThirtyVersionsAnHour`,
      `TestCheckRefusesWhatTheIntakeNeverKeeps`).
- [x] T1.3 Secrets are refused on the worker and at the broker (`TestCollectRefusesWhatMustNotLeaveTheComputer`,
      `TestPublishRefusesBeforeAnythingLeavesTheComputer`, `TestIntakeRefusesAConnectorValueNamingTheFileAndLine`,
      `TestFindSecretNamesTheFileAndLineNeverTheValue`, `TestASecretNeverReachesAnArtifact`).
- [x] T1.4 An html page runs in the sandbox under its token only (`TestATokenOpensOnlyWhatItWasSignedForUntilItExpires`,
      `TestOpenSignsAnAddressOfOneVersionForAnHour`, `TestServePassesOneFileOfTheClaimedVersionUnderTheContentHostsHeaders`,
      `TestServeOpensNothingElse`, `TestTheContentHostIsANameOfItsOwn`, `TestTheContentGateKeepsPagesOnTheirOwnHost`,
      `TestAnHTMLPageRunsOnlyInItsSandbox`).
- [x] T1.5 The coordinator attaches and never publishes (`TestTheCoordinatorShowsArtifactsButNeverMakesThem`,
      `TestPostMessageShowsAnArtifactAThreadPublishedAtItsLiveVersion`,
      `TestCoordToolPostsNoMessageWithAnArtifactTheProjectDoesNotHave`).
- [x] T1.6 Claude Code's own artifact tools are off, drafts stay out of commits, and the tools reach the project
      (`TestArtifactToolsAreOff`, `TestAWorktreeLeavesArtifactDraftsOutOfItsCommits`,
      `TestArtifactToolsReachTheProjectOverTheMachinesLink`).
- [x] T1.7 The core's artifact records and views (`artifacts_test.rs`, 4 tests).
- [x] T1.8 The web app's row, See all, chips and viewer (`artifacts.test.tsx`, `ArtifactScreen.test.tsx`,
      `ArtifactsScreen.test.tsx`, `load.test.ts`, Playwright `tests/artifacts/artifacts.spec.ts`).
- [x] T1.9 The Apple apps' rules and screens (`ArtifactWordsTests`, `EscapeTests`; UI tests `ArtifactsTests` on the
      iPhone and the iPad). 2026-12-18: PR 239's iPhone run and the iPad run of `ArtifactsTests` and
      `ArtifactKindsTests` passed.
- [ ] T1.9b The boards `ArtifactsShotsTests` and the Mac flow in `mac_pictures_artifacts.py` on the released code:
      not run (pictures for review, not a check); left open in the coding checklist.
- [x] T1.10 A project's artifacts, their versions and their files go with it to another computer, its standby's copy
      and its backup, and go when it is deleted (`TestAProjectsArtifactsGoWithIt`).
- [x] T1.11 The source in git and a person's edit as the next version (`TestOnlyPlainTextWithNoSecretGoesInGitAsItIs`,
      `TestTheManifestNamesTheVersionAndQuotesWhatPeopleWrote`, `TestAPersonsEditOnTheBranchIsTheNextVersion`,
      `TestRawServesOneFileOfAVersion`, `TestARunListsAndFetchesTheProjectsArtifacts`).

## Phase 2

- [x] T2.1 Each kind's entry and schema (`TestKind*`).
- [x] T2.2 The core's views and the diagram's layout (`kinds_test.rs`, `diagram_prop_test.rs`).
- [x] T2.3 The web's kinds, versions and comments (`kinds.test.tsx`, `Versions.test.tsx`, `Comments.test.tsx`,
      Playwright `kinds.spec.ts`, `kinds.phone.spec.ts`).
- [x] T2.4 Versions and comments on the project side (`TestComment*`, `TestVersions*`).
- [x] T2.5 A comment wakes the thread that answers it (`TestACommentWakesTheThreadThatAnswersIt`).
- [x] T2.6 Proposals, review and retract (`TestProposal*`, `TestRetract*`,
      `TestTheCoordinatorShowsArtifactsButNeverMakesThem`, `TestAProposalIsReviewedByTheCoordinator`).
- [x] T2.7 Pinned libraries (`TestLib*`, `TestAPageLoadsOnlyPinnedLibraries`).
- [x] T2.8 The Apple apps' kinds, versions and comments (`ArtifactWordsTests`, UI tests `ArtifactKindsTests`).
      2026-12-18, on the iPhone and the iPad.

## Phase 4

- [x] T4.1 Rows on the project side (`TestRowsAreKeptCheckedAndToldToEveryApp`).
- [x] T4.2 A live page's rows from the agent, the app and a script (`TestALivePageKeepsRowsEveryoneChanges`).
- [x] T4.3 A person's edit (`TestAnEditIsTheNextVersionInYourName`, `TestYourEditIsTheNextVersion`).
- [x] T4.4 A schedule's later run takes its artifact on (`TestAScheduleLaterRunTakesItsArtifactOn`).
- [x] T4.5 The web's bridge and editor (`bridge.test.ts`, `Edit.test.tsx`, Playwright `live.spec.ts`).
- [x] T4.6 The Apple apps' bridge calls and editor (`ArtifactBridgeCallTests`, UI test
      `ArtifactsTests.testYourEditOfADocIsItsNextVersion`). 2026-12-18.
