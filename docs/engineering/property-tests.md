# Property tests for past bugs

Every bug fixed in this repo gets a property test where one fits: a test that states the rule the fix restored and
checks it against generated inputs, not only the one case that failed. They are the one exception to "tests are
end-to-end only": an end-to-end test shows the case that broke works again, and a property test keeps the rule from
breaking another way.

## How they are written

- Go: [rapid](https://pkg.go.dev/pgregory.net/rapid), in a `*_prop_test.go` file beside the code it checks. Run
  `mise run //services:props` (all of them, about two seconds) or `go test ./internal/<package>` for one.
  `mise run //services:check` runs them too.
- The test's comment names the bug and its fix, then the property in one sentence. Keep that shape.
- A test must fail when its bug is put back. Check that by hand before the test goes in, and say so in the pull
  request.
- When the rule sits inside code that talks to a database or a process, move the rule into a small function with no
  input or output of its own and test that (`liveChat`, `setupLoop`, `ownHome`, `pageTakesTicket`, `mcpConfig`).
- rapid shrinks a failure to its smallest case and saves it under `testdata/rapid/`. Fix the bug, then delete the
  file; they are not committed.
- A fix for a bug in Go ships with its property test and its row below.

## The bugs

| Bug | Fix | Property | Test |
| --- | --- | --- | --- |
| Real workers ran without the agent tools: the MCP config held `"env": null` and Claude Code drops a server with a null field | PR 35, `73ba121` | For any MCP server (HTTP or stdio; nil, empty or filled maps and lists) the config holds no null anywhere and names only that server | `claudecode.TestMCPConfigHasNoNull`, `codex.TestConfigHasNoNull` |
| The coordinator answered twice: text it wrote after `post_message` streamed into the chat as a second message | PR 23, `1bded40` | For any live output, no text reaches the chat after the reply's `post_message`, every text before it does, `post_message` never shows as a tool call, the rest passes through once and in order | `chat.TestLiveChatNothingAfterTheReply` |
| The same, across batches | PR 23, PR 101 | However the live output is cut into batches, the chat gets the same events | `chat.TestLiveChatBatchingDoesNotMatter` |
| An output chip split a folded tool row: an agent's own tool call overtook the run's batched events | PR 86, `1422281` | For any mix of adds, sends and acknowledgements (late, repeated, ahead), the spool hands out exactly the unacknowledged events, in order, numbered from 1 with no gap | `spool.TestSpoolKeepsOrderUntilAcknowledged` |
| The same | PR 86, `1422281` | With a sender of any batch size, the broker has every event added before `Drain` when `Drain` returns, so a call sent after it can't overtake them | `spool.TestDrainLeavesNothingBehind` |
| A message posted with `post_message` landed ahead of the text written before it | PR 101, `3aeb2e3` | For any run of host output and tool calls, everything written before a tool call is sent before it, in the order written | `coordinator.TestSettleSendsTextBeforeTheToolCall`, `coordinator.TestSettleReturnsAtOnceWhenIdle` |
| The first thread on a paired server failed with "Not logged in": any non-empty environment moved the run into its own config folder | PR 34, `7ff49df` | Whatever else is in the environment, a run gets its own folder exactly when the daemon brings the login (leased token or key helper) | `runner.TestOwnHomeOnlyForALoginTheDaemonBrings` |
| A thread that resumed under the other login or in a new work folder could not resume | PR 34, `7ff49df` | For any session id and work folder, after the carry the session is where the run looks for it with the same bytes; an existing copy is never overwritten; an id that is not a plain file name writes nothing | `runner.TestCarryClaudeSession` |
| The "Sign in to Claude" item ended after 30 minutes when nobody pasted a code | PR 39, `2166f2a` | For any run of pages, a page that ran out unused never ends the setup and never counts as a try; only three wrong codes, another failure or the daemon stopping end it; the first token wins | `logins.TestSetupLoopKeepsWaiting` |
| "Sign In with Passkey" failed with "sign in first": the passkey page always needed a ticket | PR 22, `b4869aa` | For any mode and ticket, the page opens without redeeming a ticket only for a sign-in that brings none; step-up, adding a passkey and unknown modes never do | `auth.TestOnlySignInOpensWithoutATicket` |
| Two test brokers were given the same port and one died with "address already in use" | PR 86, `52fa54f` | However many stacks ask at once, no port is handed out twice in one test process | `stack.TestFreePortNeverRepeats` (`e2e/go/stack`) |
| A thread stayed "working" forever after its daemon restarted: the daemon no longer had the run and nothing ended it | PR 127 | For any run of heartbeats, a run is reported lost exactly at the heartbeat that makes two in a row without it, never while one lists it, and one absence is reported once | `threads.TestRunIsLostAfterHeartbeatsInARowWithoutIt` |
| A message for a run whose computer was away started a second run elsewhere, or was lost | PR 127 | For any mix of holding and taking over several runs, every held message comes out exactly once, for its own run, in the order it arrived | `threads.TestHeldMessagesComeOutOnceInOrder` |
| A computer that came back and left again had its runs moved by the first leaving's timer | PR 127 | For any run of sessions connecting and ending and any waits, a computer is away exactly when its current session ended, the time away counts from that ending, and an older session ending changes nothing | `fleet.TestAwayCountsFromTheLastLeaving` |
| The end of a burst never reached the app: an event dropped from a full subscriber buffer was only noticed at the next event | PR 128 | For any buffer size and any mix of events published and read, the subscriber gets events in order and is told it is behind whenever it was not handed everything | `eventlog.TestSubscriberIsToldWhenItMissedAnEvent` |
| After 30 days a message streamed in appends came back as its last few characters and a tool call lost its output: retention kept only the last event of each item | PR 135, `25b73a2`, `5790b91`, `892be8b` | For any stored streams, any part of each old enough for retention and any place an app holds a stream up to, compaction changes nothing a screen shows: the log folds to what it did, what the app held plus the replay folds to the same, and the cursor ends at the head | `threads.TestRetentionFoldsLikeBefore` (`e2e/go/threads`; restarts the broker for every case, so 20 cases, about 35 seconds) |
| An environment set to "ask every step" put a card in the Inbox for every host a run reached, and the coordinator relayed each one into the chat | PR 138 | Whatever the modes, the network settings and the host, a connection is allowed or refused, never asked; with nothing blocked it is allowed | `policy.TestAConnectionNeverAsks` |

## Fixes with no property test yet

| Bug | Fix | Why not | What covers it |
| --- | --- | --- | --- |
| A finished schedule run could be read with no machine name: state and machine were two statements | PR 80, `975f84c` | The rule is about what a reader sees between two database statements; it needs Postgres and a concurrent reader | `e2e/go/schedules` `TestScriptSchedules` |
| Runs waiting on a sign-in counted toward the harness's parallel cap | `0c4afd2` | The rule is one SQL `WHERE` clause (`CountActiveRunsByHarness`) | `e2e/go/logins` |
| Two runs on one thread; a finished run changed state again; a paused thread kept a run | PR 127 | The rules are a unique index and an SQL `WHERE` clause (`runs_one_active`, `SetRunState`), and `Place` and `MoveRun` around them | `e2e/go/threads` `TestMessageWhileTheComputerIsAwayStartsNoSecondRun`, `TestRunLostInADaemonRestartStartsAgain`; the model `docs/engineering/formal/Runs.tla` checks every ordering |
| The same batch of run events was stored many times when two copies were handled at once | PR 128 | The rule is one transaction and a guarded update against Postgres | `e2e/go/threads` `TestSameBatchAtOnceIsStoredOnce`; `docs/engineering/formal/Delivery.tla` |
| A pairing that was cut off answered "already paired" for every new code | PR 130 | The rule is a lookup of the stored key and its status | `e2e/go/fleet` `TestPairingCutOffAfterJoiningCanBeFinished`, `TestPairingCutOffBeforeApprovalCanBeFinished`, `TestRemovedComputerCannotPairAgain` |
| A thread waiting for a subscription slot did not start when you paused the thread holding it: only the daemon's late word that the run ended retried waiting threads, and it comes for a run already ended | `fix/pause-frees-slot` | The rule is which broker steps call `ReplacePaused`; it needs a broker, a daemon and two threads | `e2e/go/threads` `TestPausingAThreadStartsTheOneWaitingForItsSlot`; `e2e/web` settings spec |
| iPhone tab bar came back a second late after a pop | PR 83, `2e45476` | Swift; the rule (`Nav.barHidden`: hidden exactly while a page that owns the screen is in the tab's stack) is a good property, but the Apple project has no unit test target | `e2e/apple` chrome probe test |
| iPhone chat drew a thread's connector twice; the Reconnecting capsule showed over a load error; Mac search ended on a label | `40aec34`, PR 40, `e3488ac` | Rules about what a SwiftUI view draws | `e2e/apple` screenshot tests |
| Every merge was uploaded to TestFlight twice with clashing build numbers | `4b88609` | Workflow and build-number arithmetic in `testflight.yml` | The workflow's own guard |
| Widget display name, placeholder screen, TestFlight locale, release workflow | PR 10, 11, 14, 18 | Configuration, no input to generate | |
| Test-only fixes: stale and racy end-to-end tests | PR 80, 86, 113, 115 | The fix is the test | |

## Rules that never broke

Some rules were checked in the invariants pass ([formal/README.md](formal/README.md)) and held. They get a property
test too, so they stay true.

| Rule | Test |
| --- | --- |
| For any cron expression and moment, the next run is strictly later, on a whole minute, matches the expression, and no earlier minute matches | `cronexpr.TestCronNextIsTheFirstMatchingMinuteAfter` |
| In any time zone, clock changes included, the next run is strictly later and the same from any moment before it | `cronexpr.TestCronNextInAnyZone` |
| For any request and set of computers, a thread is paused with no computer named, or placed on a listed computer that is approved, connected, not avoided, fitting in role and environment, with room, and with a harness it has and the request allows | `placement.TestPlaceOnlyPicksAComputerThatFits` |
| For any stored stream and any place an app holds it up to, what the app held plus the folded replay folds to what the whole log folds to, the seqs rise, and the cursor ends at the head | `threads.TestReplayFoldsLikeTheLog` (`e2e/go/threads`) |

No bug fix so far was in the Rust core or the web packages, so there are no proptest or fast-check tests yet. The
first one brings the library with it.
| A message sent to a thread right after it started was lost without a trace: the daemon handed the assignment and the message to two goroutines, and when the message's ran first the run was not known yet | This pull request | For any runs and messages, each sent after its run's assignment, every message is kept for its run in order before any harness has started | `runner.TestAMessageAfterTheAssignmentFindsTheRun` |
| A file downloaded from a project on its computer came back with a block of wrong bytes, about one time in thirty: a piece of the answer was copied after the lock was let go, and the handler's next write moved what the buffer held | This pull request | However the handler's writes and the broker's reads take turns, the pieces put together are the bytes the handler wrote | `host.TestThePiecesOfAnAnswerAreWhatTheHandlerWrote` |
| A thread's changes, read while the agent was writing files, could include a file that holds secrets (`.env`) with its contents: the files to check were listed before the work folder was staged, so a file written between the two was staged unchecked | This pull request | Whatever files appear while the commit is made, and whenever, no file whose name says it holds secrets is in the commit | `checkpoint.TestNoSecretNamedFileIsInTheCommitWhateverIsWrittenMeanwhile` |
| A run of a project on its computer never waited for a shared sign-in that had ended or whose computer was off, and started a sign-in of its own: when the control side had no sign-in to give, the lease it had filled in was dropped on the way back | This pull request | Whatever the control side writes into a lease, and whether or not it gives a sign-in, the project side across the seam reads the same lease and the same answer | `remote.TestALeaseCrossesTheSeamWhetherOrNotItCarriesASignIn` |
| A message sent to a thread a few milliseconds after it started was never delivered: before the thread's first run existed it tried to start a run of its own, lost to the first one and was dropped; it could pass the run's assignment and reach a computer that did not know the run yet; or it was held for the run in the moment the run arrived, after the one who saw it arrive had looked for held messages | This pull request | However soon after a thread starts a message is sent to it, the agent gets the message | `onhost.TestAMessageSoonAfterAThreadStartsReachesIt` (`e2e/go/onhost`) |
| An app that began to follow a chat while the computer that keeps it was away, or still connecting after the broker came back, got nothing, and still nothing once the computer was back: the first read failed and the app's place on the stream was given up | This pull request | Whenever an app starts to follow a chat, it has the whole chat once the chat's computer is connected, and new messages once each | `onhost.TestAChatOpenedWhileItsComputerIsAwayFillsInWhenItIsBack` (`e2e/go/onhost`) |
| An app that followed a chat while the chat's computer was away got nothing when the project's standby took it over: its place on the stream waited for the computer that was gone. An app that had seen events the first computer wrote after the last copy could also take a new event for one it had, because both had the same number | This pull request | Whenever a project comes to run on another computer, every app that follows its chat has the whole chat from that computer, and what is said next arrives once | `chat.TestAChatFollowedWhileItsComputerIsAwayFillsInFromTheStandby` (`e2e/go/chat`) |
| The secrets a thread needs never reached its run when the project was on its computer: the broker wrote them into a map that did not come back across the tunnel, and placement read the list of secrets from the project computer's own records, which hold none | This pull request | Whatever the secrets, the run's computer gets every one of them whole, no other computer gets any, and no value is in anything that crosses to the computer that holds the project | `grants.TestASecretCrossesOnlyToTheComputerItIsGrantedTo` (`services/internal/broker/grants`) |
| The Schedules tab (iPhone and Mac) showed "No schedules yet" for schedules of a project on its computer, and never a failed run: `schedule.list` with no project was answered from the broker's own records only | This pull request | `schedule.list` with no project has every schedule that `schedule.list` for each listed project has, with the same last runs, wherever each project's records are | `onhost.TestTheSchedulesTabHasTheSchedulesOfProjectsOnTheirComputers` (`e2e/go/onhost`) |
| A run's changed files went up at turn end with no Content-Type, which `proto/openapi/daemon.yaml` refuses; the e2e OpenAPI check found it | This pull request | For any file and version, the upload is a PUT of exactly the file's bytes, named `application/octet-stream`, on that file's path with the version the run had | `runner.TestFilePutSaysWhatItSends` |
| A project made right after its computer was approved stayed on the broker for twenty seconds: the broker asked the computer to wake once, before its daemon had connected, and never again | This pull request | For any run of sessions connecting and ending, a wait with no time left gives the current session or none, and a wait that began while the computer was away gives the session it connects with | `computers.TestWaitGivesTheSessionAComputerConnectsWith` |
| VS Code in the web app was a refused frame: the editor server's own `frame-ancestors 'self'` stayed beside the broker's | this change | Whatever policies the editor server sends, the answer has exactly one frame rule, the broker's, and every other directive is still there, in order | `editor.TestOnlyTheAppMayFrameTheEditor` |
