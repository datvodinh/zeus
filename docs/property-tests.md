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

## Fixes with no property test yet

| Bug | Fix | Why not | What covers it |
| --- | --- | --- | --- |
| A finished schedule run could be read with no machine name: state and machine were two statements | PR 80, `975f84c` | The rule is about what a reader sees between two database statements; it needs Postgres and a concurrent reader | `e2e/go/schedules` `TestScriptSchedules` |
| Runs waiting on a sign-in counted toward the harness's parallel cap | `0c4afd2` | The rule is one SQL `WHERE` clause (`CountActiveRunsByHarness`) | `e2e/go/logins` |
| iPhone tab bar came back a second late after a pop | PR 83, `2e45476` | Swift; the rule (`Nav.barHidden`: hidden exactly while a page that owns the screen is in the tab's stack) is a good property, but the Apple project has no unit test target | `e2e/apple` chrome probe test |
| iPhone chat drew a thread's connector twice; the Reconnecting capsule showed over a load error; Mac search ended on a label | `40aec34`, PR 40, `e3488ac` | Rules about what a SwiftUI view draws | `e2e/apple` screenshot tests |
| Every merge was uploaded to TestFlight twice with clashing build numbers | `4b88609` | Workflow and build-number arithmetic in `testflight.yml` | The workflow's own guard |
| Widget display name, placeholder screen, TestFlight locale, release workflow | PR 10, 11, 14, 18 | Configuration, no input to generate | |
| Test-only fixes: stale and racy end-to-end tests | PR 80, 86, 113, 115 | The fix is the test | |

No bug fix so far was in the Rust core or the web packages, so there are no proptest or fast-check tests yet. The
first one brings the library with it.
