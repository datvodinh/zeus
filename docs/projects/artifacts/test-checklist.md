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
- [ ] T1.9 The Apple apps' rules and screens (`ArtifactWordsTests`, `EscapeTests`; UI tests `ArtifactsTests` on the
      iPhone and the iPad, the boards `ArtifactsShotsTests` and the Mac flow in `mac_pictures_artifacts.py`).
- [x] T1.10 A project's artifacts, their versions and their files go with it to another computer, its standby's copy
      and its backup, and go when it is deleted (`TestAProjectsArtifactsGoWithIt`).
- [x] T1.11 The source in git and a person's edit as the next version (`TestOnlyPlainTextWithNoSecretGoesInGitAsItIs`,
      `TestTheManifestNamesTheVersionAndQuotesWhatPeopleWrote`, `TestAPersonsEditOnTheBranchIsTheNextVersion`,
      `TestRawServesOneFileOfAVersion`, `TestARunListsAndFetchesTheProjectsArtifacts`).
