# Approvals and questions

What an agent may do on its own, what asks a person, and how a question reaches you and is answered.

## Approvals and policy

Agents work on their own (contract 16, 2026-11-27). Policy allows by default, the network is open except for a block
list, and only a short list still confirms with you, as a question ([Questions](#questions)).

Code: `project/policy` (pure), `project/inbox/approvals.go`, `worker/daemon/hook`.

How a request reaches the broker:

- Claude Code: a `PreToolUse` hook on every tool (`daemon hook`, 30-minute timeout so a run can wait on the Inbox).
  Claude Code runs with `--permission-mode bypassPermissions` because the hook is the gate. The session's own agent
  tools (`mcp__agent__*`) are always allowed; they only talk to the broker.
- Codex: app-server approval requests (`approvalPolicy: untrusted`), answered by the daemon. Codex also asks before
  each MCP tool runs (`mcpServer/elicitation/request`, seen on Codex 0.166 and 0.179): a tool call of the session's own
  server is accepted, as the agent tools are on Claude Code, and any other question (another server, a form to fill)
  is declined, because nobody is there to answer it (`harness/adapters/codex/elicitation.go`).
- OpenCode, Gemini CLI, Grok Build: ACP `session/request_permission` (each agent is configured to ask for every
  command, edit and fetch).
- Computer actions: the daemon asks before each `computer_*` action of its own agent; Claude Code's computer tools
  go through the hook like any tool.
- Network: the egress proxy asks once per host (policy answers at once unless the host is blocked).

The broker fills in the trusted fields (machine, project, thread, harness), then
`policy.Decide` checks **deny rules, then the short list, then allow rules (with saved always-allow rules), then ask
rules, then allows**. Defaults (`policy.ForModes`):

- Always blocked, even when approved, refused with a reason and no card: `rm -rf /`, `rm -rf /*`, `rm -rf ~*`,
  `git push --force`, `git push -f`, `mkfs`, `dd ... of=/dev/*`; and the hosts cloud metadata and link-local addresses
  use (`169.254.*`, `fd00:ec2::254`, `metadata.google.internal`, `metadata.goog`) plus Settings > Network's block list.
- The short list confirms in every mode, even over an allow rule: capability writes, publishing (`npm`, `pnpm` or `yarn publish`, `cargo publish`, `twine upload`, `docker` or `podman push`,
  `gem push`, `uv`, `poetry` or `flit publish`, `dotnet nuget`, `gh release`, `gh pr merge`) and `git push` to the default branch of the project's repository, or to `main` or `master`, which
  always count. The broker asks the git host for the default branch only for a command that pushes, and keeps it
  ten minutes (`forge.DefaultBranch`); while the host cannot say, `main` and `master` still ask. Pushing any other
  branch and opening a pull request ask nothing. Whatever is allowed here, the broker's gate takes a push only to
  the thread's own branch `thread/<id>` ([secrets.md](../infrastructure/secrets.md#the-push-gate)), so the card
  matters for a push that does not pass the gate: a remote over SSH, or a credential of the person's own on the
  computer.
- The agents' mode (Settings > Approvals > Agents, `Settings.agent_mode`): `auto` (the default) adds nothing;
  `ask_installs` also asks for installs (the package managers' install and add commands, and any `sudo`) and deploys (`*deploy*`, `kubectl apply`, `helm upgrade`, `terraform apply`,
  `wrangler`, `fly` and the like); `ask_every` asks for every step except reads and connections.
  A connection is never a card in any mode: a host is reached, or refused by Settings > Network. The retired `ask_risky` reads as `auto`.
- Paying and messaging people as you cannot be detected reliably, so the worker brief tells agents to ask first.

The project's policy file (`project/inbox/policyfile.go`): in a project with a repository the policy is
`.zeus/policy.yaml` on its integration branch, with the agents' mode, Settings > Network and the saved always-allow
rules that apply to the project (`policy.File`). Settings write it: the project side renders it from Settings every
`-pull-poll` and commits it through the state writer when the render changed, so a change in Settings reaches every
project's file and replaces one kept before. The policy check reads the version it trusts (`policy_files`): the one
the state writer wrote, or a change on the branch you kept. A file cannot loosen the always-blocked commands or the
short list: it has no way to mark a rule firm or always blocked.

- **A change on the branch waits for you** ([storage.md](../infrastructure/storage.md#one-writer)). A version of the
  file the writer did not make (an edit on the git host, a push, a merge you made from an app) is held as a
  `repository_change` card: until you decide, the policy stays as it was; Approve and the kept file is the project's
  policy until Settings change; Deny and the writer puts its own version back. A card nobody answers in 7 days is
  put back.
- **The coordinator never merges it.** Its merge of a pull request that touches `.zeus/` is refused
  ([coordinator.md](coordinator.md#what-it-does-and-cannot-do)), so a thread's change to the policy reaches the
  branch only through a merge of yours, which is held like any other change.
- A computer action that sends, buys or deletes is on the short list (`cu_action:send`, `cu_action:buy`,
  `cu_action:delete`). Every `computer_click` and `computer_key` states its intent (look, navigate, fill, send, buy
  or delete; a call without one is refused before anything happens), and right before acting the daemon reads the
  label under the click, or of the focused element for a key that commits (enter, space, ctrl+enter), from the
  screen's accessibility names, else by OCR. The stricter of the intent and the label's words wins (buy over delete
  over send). The card reads "Send on the desktop: click Send (intent fill)" with the intent, the label and the
  agent's reason. Any other computer action is plain `cu_action`, allowed. Labels are matched in English only
  ([gaps.md](../../engineering/gaps.md#security)).

```mermaid
flowchart TD
  req["A step: tool call, command, edit, host"] --> fill[Broker fills in machine, project, thread, harness]
  fill --> deny{Deny rule?}
  deny -- yes --> blocked[Refused with a reason, no card]
  deny -- no --> short{On the short list?}
  ask{Scheduled run?}
  short -- yes --> ask
  short -- no --> allow{Allow rule or a saved Always?}
  allow -- yes --> ok[Allowed]
  allow -- no --> askr{Ask rule?}
  askr -- yes --> ask
  askr -- no --> ok
  ask -- yes --> refused["Refused at once, a line in the run's log"]
  ask -- no --> q[Question from policy in chat, thread and Inbox]
  q -- "Allow or Always" --> ok
  q -- "Don't allow, or 30 minutes pass" --> no[Denied]
```

A step that asks waits on an approval, shown as a question from policy in the chat, the thread and the Inbox, and the
call blocks until you answer or the item expires (30 minutes, then deny).
Identical pending requests collapse into one card with a count. Resolving is possible only from an app session:

- "Always" saves an allow rule scoped to the project, action and pattern (optionally a harness and an expiry). It
  never overrides the short list, and is never saved for `secret`, `peer_message`, `push_branch`, `pair` or
  capability writes. The saved rules are listed and removed with `rule.list` and `rule.delete`.
- A new computer's pairing card expires after 15 minutes, not 30.
- Every decision is in the `audit` table with who made it.
- Scheduled runs are unattended: a step that would ask is refused at once, with a line in the run's log and no card.
- Without a card: a secret leases by name; messages between threads are delivered with their trust label (holding
  them is a setting, `Settings.inbound`, off by default); a schedule you make, and an agent schedule the coordinator
  makes that names no connection, is active at once, the coordinator's shown in the chat (its script schedules and
  any naming a connection wait for you, [schedules.md](schedules.md#schedules)); a thread whose work outgrows a
  checkpoint pushes its own work branch `thread/<id>`.

## Questions

What reaches you from a thread is a question (contract 16), never a request to approve a routine step. Code:
`project/inbox/questions.go`.

| Source | How | Shape |
| --- | --- | --- |
| Agent | `ask_user {questions[1-4], allow_text}`: each `{question, header, options[2-4]{label, detail}, recommended, multi}` | `from: agent` |
| Coordinator | `request_decision {question, options, recommended}` (or `questions` in the same shape) | `from: coordinator` |
| Policy | A step on the short list ([Approvals and policy](#approvals-and-policy)) waits on its approval and shows as a question with `action`, `detail` and the options Allow and Don't allow; the approval carries `question` so the apps draw only the question | `from: policy` |

- **One item, three places.** `question.asked` with id `q:<id>` on `chat:<project>`, `thread:<id>` and `inbox`;
  `question.answer {id, answers[{chosen[], text}], from: chat | inbox | thread}` from any of them; the first answer
  wins and `question.answered` folds every copy (with `answered_from` and `answered_by`). `question.list` returns the
  open ones.
- **Asking doesn't stop the work.** `ask_user` waits up to 2 minutes (`-question-wait`) and returns the answers, or
  `{pending: true}`; the agent goes on with what does not depend on it, and the later answer reaches the thread as your
  message (trust `human`). A thread is `needs_you` while a confirmation from policy waits, and when its turn ended with a question open. Resolving a thread
  closes its open questions (`state: closed`). A question from an agent or the coordinator never expires; a
  confirmation from policy is an approval underneath and is denied after 30 minutes.
```mermaid
sequenceDiagram
  participant A as Agent
  participant B as Broker
  participant Y as You (chat, thread or Inbox)
  A->>B: ask_user, 1 to 4 questions
  B->>Y: question.asked on chat, thread and inbox
  alt answered within 2 minutes
    Y->>B: question.answer
    B-->>A: the answers
  else no answer yet
    B-->>A: pending
    Note over A: goes on with what does not depend on it
    Y->>B: question.answer, later
    B->>A: your answer, as a message with trust human
  end
  B->>Y: question.answered folds every copy
```

- **Pushed** to the native apps as "Question · \<thread\>", category `question`, never with the question's text.
- `message_coordinator {question: true}` still works for one release: a one-line question answered in your own words.
