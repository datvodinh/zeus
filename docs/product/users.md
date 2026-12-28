# Users: the value they get and how they use it

Who the product is for, what they get from it, and how they use it day to day. [model.md](model.md) says what the
product is made of; this page is the same product seen from the person using it.

Where a section describes what is designed and not built yet, its heading says **Designed**. The value described here
is the value the product is built to give. Nobody outside the team has used it yet: what is known about how people
see it comes from the owner using it every day, and from the owner's own words when deciding how it should behave,
quoted from [the interaction contract](interaction-contract.md). [What we do not know yet](#what-we-do-not-know-yet)
lists what still has to be learned from real users.

## Who uses it

| Who | Today | What they want |
| --- | --- | --- |
| **A small software team or agency**, three to twenty people: the first user ([model.md](model.md#who-it-is-for)) | Agent CLIs run by hand in a terminal on each machine; context carried between them by people; or people paid for work agents could do | Agents that keep working, on the machines they already have, without someone holding each one |
| **The owner**, the first person to use it | One workspace, several computers, coding and running infrastructure | "The UI is like I am remote control Claude from my iPhone" (contract section 20) |
| **Someone who runs a business**, shown on the landing page's `/team` page ([apps.md](apps.md#the-landing-page)) | Work in marketing, sales, support and finance done by people | An agent team that delivers outcomes, with no machines or setup to think about |

The users are technical. The repository is part of the product, not hidden behind it: people read and change
runbooks, agent roles and notes as files in git. A project need not be about code, but the people who run it can use
git. The business reader of `/team` is a pitch the product does not serve yet: it still needs a broker, paired
computers and a GitHub repository.

## What they get

The reason to use it is **agents that keep working**: on the team's own computers, while nobody watches, and asking
only when it matters. Each row below is one thing a user notices, and where it stands.

| Value | What the user notices | Built |
| --- | --- | --- |
| **One chat, not a terminal per machine** | They say what they want to the project's coordinator. It answers short questions itself and turns real work into threads on whichever computers have what the work needs. They never pick a machine | Yes ([agents/coordinator.md](agents/coordinator.md)) |
| **Work that runs without them** | Agents run commands, install, edit and reach the network without a card. Only a short list asks: capability writes, publishing, pushing to a default branch, paying, messaging people as them | Yes ([agents/approvals.md](agents/approvals.md#approvals-and-policy)) |
| **One place for what needs them** | Every question from every project lands in one Inbox and in the chat it came from; answering it in one place answers it everywhere | Yes, on the broker and the apps |
| **Any harness they already pay for** | Claude Code, Codex, OpenCode, Gemini CLI, Grok Build and a computer-use agent, each signed in once on its worker | Yes ([infrastructure/harnesses.md](infrastructure/harnesses.md#sign-ins-and-limits)) |
| **Real computers, always on** | Agents run around the clock on the team's servers and desktops, and use their real apps, sign-ins and hardware. They can watch a computer-use run live without disturbing it, and drive a computer's real screen; a full remote desktop of a worker is coming | Yes ([apps.md](apps.md#live-screens)) |
| **Their machines, their data** | Conversations, history and sign-ins stay on their own computers. A standby computer takes a project over when its own is off; a backup phrase only they hold opens the backups | Yes ([infrastructure/README.md](infrastructure/README.md)) |
| **Work that lands as pull requests** | Results show in the chat as a pull request number with its checks. The coordinator merges into the integration branch; they alone merge into the default branch, from any app | Yes ([infrastructure/git.md](infrastructure/git.md#pull-requests-and-changes)) |
| **Work at night and on a timer** | Schedules run an agent or a script by cron, every N or once, and open a thread with what they did | Yes ([agents/schedules.md](agents/schedules.md#schedules)) |
| **A project that remembers** | An agent ends with its thread, and what it learned stays: the coordinator keeps the project's progress and memory and hands them to the next one, on whatever computer and harness that runs | Yes ([agents/coordinator.md](agents/coordinator.md#project-memory)) |
| **Work that outlives a restart** | An update, a restart or a crash loses nothing, and changes neither the chat nor the thread. When a computer is gone for good, a new agent goes on elsewhere from what the project has | Yes ([infrastructure/workers.md](infrastructure/workers.md#agents-that-outlive-the-daemon)) |
| **A project shared by a team** | One chat a project for everyone; anyone asks for work; members who approve make rules | Designed ([team-workspaces](../projects/team-workspaces/README.md)) |
| **Usage they can see, never capped** | Each account's windows and time to reset, cost by project and agent, a warning at 80%, a backup account at a provider's limit; stop everything at once | Designed ([usage](../projects/usage/README.md)). Today a $20 daily cap stops API-key runs ([infrastructure/harnesses.md](infrastructure/harnesses.md#usage-meters)) |

What they should not notice: which machine or harness ran a thread. The machine stands in the thread's bar for who looks,
the agent in the model picker, neither in the chat.

## How they use it

### Once: set up

1. **Run a broker** and open the setup link it prints; the first person to open it owns the workspace
   ([infrastructure/run-a-broker.md](infrastructure/run-a-broker.md)).
2. **Pair computers that stay on**: servers and desktops (Linux, macOS, Windows). Each runs the daemon and keeps one
   connection to the broker. A worker is where agents run day and night, so a laptop that sleeps or travels is not
   the computer to pair ([infrastructure/workers.md](infrastructure/workers.md#which-computers-to-pair)).
3. **Sign in each harness on its worker**, with the subscription or key the team already has. No sign-in is typed
   into the app.
4. **Make a project**: a name, the computer its coordinator runs on, and one GitHub repository, which becomes the
   project's memory.

### Two modes: plan at the desk, run from the phone

People use two kinds of device for two kinds of work, the way a project is worked in documents: first decided with
care, then carried out.

| Mode | Where | What the user does |
| --- | --- | --- |
| **Focus** | A desktop: the Mac app, or the web app on a big screen | Deep work. Defines the project: its structure, the plan, the checklist of tasks. Reads what agents produce with care (designs, decisions, diagrams, reports), weighs the risks, and decides. Reviews the pull requests that need a close read |
| **Execution** | The iPhone | Follows progress while agents carry the plan out on their own. Answers questions and confirmations in the Inbox, approves, steers or stops a thread, merges what is small |

The phone is not a small desktop. It is where decisions that were already framed at the desk get made in a few
seconds, wherever the user is. Building the iPhone app first ([apps.md](apps.md)) is about the execution phase,
which is most of the time a project runs.

### A piece of work, start to finish

```mermaid
flowchart LR
  subgraph desk [Focus: desktop]
    define[Define the project, plan and checklist]
    read[Read the agents' designs and decide]
    review[Review the work that needs a close read]
  end
  subgraph phone [Execution: phone]
    progress[Follow progress]
    inbox[Answer and approve in the Inbox]
  end
  define --> run[Threads run on the workers]
  run --> read
  read --> run
  run --> progress
  run -->|a question or a confirmation| inbox
  inbox --> run
  run --> review
  review -->|reopen| run
  review -->|merge or accept| done[Done]
```

1. **Define, at the desk.** The user sets out the project: what it is for, how the work is structured, the plan and
   its checklist. They ask the coordinator in the project chat; it answers at once, plans, and shows a live row for
   each thread it starts.
2. **Read and decide, at the desk.** Early threads often return a design, a comparison or a plan rather than code.
   The user reads them in full, diagrams included, and decides; the decisions go back into the chat and the
   project's files.
3. **Let it run.** Agents carry the plan out on their own. Threads split across computers when the work needs it:
   code on a Linux server, a Safari check on a Mac, a production query through a capability node. A thread moves to
   another computer when one goes off, and the chat says so in one line.
4. **Follow and answer, from the phone.** Pushes, Widgets and a Live Activity show how far each thread is. A question
   arrives in the Inbox with two to four options and a recommended one, and so do the few confirmations that still
   ask. Asking does not stop the work: the agent goes on with what does not depend on the answer. A question the
   user swipes away is set aside, and the agent goes on with its own judgement.
5. **Review.** A thread is ready for review with its outputs: a pull request, files, screenshots. A small change is
   read and accepted on the phone; a large one waits for the desk, where the user reads the diff, asks the thread
   about the lines they hold, and accepts or reopens it. The coordinator merges into the integration branch; the
   user merges into the default branch.

### Now and then

- **Watch a screen, or drive a real one.** A computer-use run is watched live without input. A computer's real
  screen can be driven once you turn it on; a full remote desktop of a worker is being built, in the web app first
  ([remote desktop](../projects/remote-desktop/README.md)).
- **Steer a thread.** Send it a message, pause it, resume it, or move it to another computer.
- **Hand over what repeats.** Ask the coordinator for a schedule, or make one in the app.
- **Look after the project's computer.** Move the coordinator to another computer, choose a standby, turn on backup,
  restore a project onto a new computer from the backup phrase.

## What it is used for

| Use | What the user asks for | What comes back |
| --- | --- | --- |
| Shipping a feature across a codebase | One feature that touches the web app, the API and a library in the project's repository | One thread for each part, pull requests into the integration branch, one pull request for the user to merge |
| Keeping client sites healthy | Checks across forty sites, on a schedule | Threads only where something broke, with a fix as a pull request |
| Train, evaluate and write up | A model trained on a GPU computer, evaluated, and a report written | Results and the report as files, while the user travels |
| Testing in a real browser or app | "Check the refund flow in Safari" | A computer-use thread on a Mac, watched live, with screenshots |
| Running infrastructure | Keep the fleet of servers healthy | A schedule whose agent checks the servers as the runbooks say; each incident ends with an incident file, a message to the team and a pull request improving the runbook ([model.md](model.md#an-example-running-infrastructure)) |

The first three are the examples the landing page shows; what comes back for them is how the product would handle them, not a record of real use. Running infrastructure is the first project that is not code.

## What the user does and what the product does

| The user | The product |
| --- | --- |
| Says what they want, in the chat | Decides which threads, computers and harnesses do it |
| Answers questions, when asked | Keeps working on what does not need the answer |
| Merges into the default branch | Merges threads' pull requests into the integration branch |
| Sets what agents may do without asking, and allows each connection and each computer | Never treats a message from an agent or from outside as the user's word |
| Can stop everything, one computer or one agent (Designed) | Shows usage, never caps it (Designed) |

The owner's words behind this split: "the goal is for the agent to work autonomously, not to stop and ask meaningless
questions" (contract section 16), and "all the decision that need me should both go in inbox and go inside the
coordinator message" (contract section 15).

## What we do not know yet

There is no research with outside users. These are the beliefs the product is built on, and what would show they are
wrong:

| Belief | It is wrong if |
| --- | --- |
| A project's memory is enough for agents that do not last | Users tell every new thread the same things again, or ask for an agent that stays |
| A team runs agents on subscriptions it already pays for | Most runs are on API keys, and cost, not windows, is what users watch |
| Asking only for the short list is enough control | Users turn on "ask for installs" or "ask for everything", or undo agents' work often |
| People plan at the desk and run the work from the phone | Planning happens on the phone, or the phone app is not opened between planning sessions |
| Technical users are glad to keep state in git | Users never open `.zeus/` or edit a runbook by hand |
| A small team needs to share a project before anything else | Single users get the value without teammates |

Learning these needs a question in [research/](../research/README.md) answered with the first teams that use it, and
what usage already records. When an answer lands, this page is rewritten from it.
