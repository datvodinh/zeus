// The iPhone screens: the project chat with its members, the agents list, an agent's page and chat, a thread, the
// Inbox, and Settings > Harnesses. The iPad and Mac apps take the same groups in their own layout.
import { AGENTS, av, card, cell, chip, esc, grp, me, members, phone, said, tool } from "./ui.js";

const P = "Billing web";

const projectChat = phone(
  P,
  `${members("co")}<div class="stack">
    ${me("Is the new parser faster than the old one?")}
    ${said("co", "I asked Benchmarker to measure the <b>parser-v2</b> branch against main. It runs on the same machine as the last runs, so the numbers compare.")}
    ${card({ agent: "bench", title: "Benchmark branch parser-v2", line: "Step 2 of 4 · warming the cache", chip: chip("Working"), from: "Coordinator" })}
    ${said("co", "Doc writer finished the README update; I merged it into the integration branch.")}
    ${card({ agent: "docs", title: "Update README for the new import flow", line: "Pull request #212 merged", chip: chip("Done") })}
  </div><div class="input" style="margin-top:16px">Message the Coordinator</div>`,
  { back: true, chat: true, sub: "4 agents · 2 working" },
);

const newAgent = phone(
  P,
  `${members("co")}<div class="stack">
    ${me("Someone should keep an eye on the old billing service, CI keeps failing there.")}
    ${said("co", "I started an agent for it. It watches CI on the billing service and opens a thread when something breaks.")}
    <div class="card"><div class="top">${av("maint", { size: "sm" })}New agent<span style="flex:1"></span>${chip("Idle")}</div>
      <div class="ttl">Maintainer</div><div class="line">${esc(AGENTS.maint.role)}</div>
      <div class="line">Wakes on: messages · CI on <b>acme/billing</b> fails</div>
      <div class="acts"><span class="btn pri">Open</span><span class="btn">End Agent</span></div></div>
  </div><div class="input" style="margin-top:16px">Message the Coordinator</div>`,
  { chat: true, sub: "4 agents · 2 working" },
);

const row = (k, sub, value, live = false) =>
  cell(AGENTS[k].name, { icon: av(k, { live }), sub, value, chev: true });

const agentsList = phone(
  "Agents",
  grp([row("co", "Talks with you · every permission", "")], {
    foot: "The Coordinator is the agent you talk to by default. It starts and ends the others.",
  }) +
    grp(
      [
        row("bench", AGENTS.bench.role, "1 thread", true),
        row("docs", AGENTS.docs.role, "1 thread", true),
        row("maint", AGENTS.maint.role, "Idle"),
      ],
      { head: "Agents", foot: "An idle agent costs nothing. A message, or CI failing where it watches, wakes it." },
    ) +
    grp([cell("Ended agents", { value: "2", chev: true })]) +
    grp([cell("Threads with no agent", { sub: "One-off tasks", value: "3", chev: true })]),
  { sub: P },
);

const agentPage = phone(
  "",
  `<div class="head">${av("bench", { size: "big" })}<h3>Benchmarker</h3><p>${esc(AGENTS.bench.role)}</p>
    <p><span class="dot"></span>Working · 1 thread</p><span class="btn pri">Message</span></div>
  ${grp(
    [
      cell("Benchmark branch parser-v2", { sub: "Asked by the Coordinator · step 2 of 4", chev: true }),
      cell("Benchmark the CSV export", { sub: "Asked by you · done 2 days ago", chev: true }),
    ],
    { head: "Threads" },
  )}
  ${grp([cell("Notes", { sub: "What it learned: 9 notes, latest today", chev: true })], {
    head: "Memory",
    foot: "Only Benchmarker writes its notes. What everyone should know goes to project memory.",
  })}
  ${grp(
    [
      cell("Needs", { value: "Linux · 32 GB", chev: true }),
      cell("Pinned to a worker", { sub: "Results only compare on one machine", value: "build-box", chev: true }),
    ],
    { head: "Where it runs", foot: "Each run is told what its worker actually is: OS, hardware and apps." },
  )}
  ${grp([cell("Can start agents", { sw: false }), cell("Merges pull requests", { sw: false })], { head: "Permissions" })}
  ${grp([cell("Started by the Coordinator", { value: "3 Dec" }), cell("End Agent", { sub: "Its role and notes stay in git history", end: "" })])}`,
  { sub: P },
);

const agentChat = phone(
  "Benchmarker",
  `<div class="stack">
    ${tool(`${av("bench", { size: "sm" })}<span>You can talk to any agent. The Coordinator is still the place to start work.</span>`)}
    ${me("What did the CSV export benchmark show?")}
    ${tool("Read 2 notes")}
    ${said("bench", "Export of 1M rows: 4.1 s on main, 2.7 s on the branch, measured on the same machine. The gain is all in the writer; parsing did not change.")}
    ${me("Run it again on parser-v2 when that thread is done.")}
    ${said("bench", "Noted. I'll start it as its own thread once parser-v2 is reviewed.")}
  </div><div class="input" style="margin-top:16px">Message Benchmarker</div>`,
  { chat: true, sub: "Between threads · answers from its notes" },
);

const review = phone(
  "CSV export, again",
  `<div class="stack">
    ${me("Benchmark the CSV export on parser-v2.")}
    ${tool("Ran 3 benchmarks · 12 min")}
    ${said("bench", "parser-v2 exports 1M rows in 2.5 s, against 2.7 s on the old branch and 4.1 s on main. The table is in <b>bench/csv-export.md</b>.")}
    ${tool("Wrote 2 notes for Benchmarker")}
    ${card({ agent: "bench", title: "CSV export, again", line: "Benchmarker says the goal is met", chip: chip("Ready", "ready"), from: "you", acts: ["Accept", "Reopen"] })}
  </div>`,
  { chat: true, sub: "Benchmarker · asked by you" },
);

const outside = phone(
  "Maintainer",
  `<div class="stack">
    ${tool("<span>⚠ <b>CI failed on main</b> in acme/billing · test_invoice_rounding<br/><small>From GitHub · outside input, not your word</small></span>", "outside")}
    ${said("maint", "The rounding test fails since #208. I opened a thread to find the cause.", "woken by CI")}
    ${card({ agent: "maint", title: "Fix failing invoice rounding test", line: "Reading the diff of #208", chip: chip("Working"), from: "CI on main" })}
  </div><div class="input" style="margin-top:16px">Message Maintainer</div>`,
  { chat: true, sub: "Watches CI on acme/billing" },
);

const inbox = phone(
  "Inbox",
  grp(
    [
      `<div class="cell"><span class="t"><span class="sub">${av("maint", { size: "sm" })} Maintainer · ${P}</span>
        The fix changes how invoices round half cents. Which rule should it keep?
        <span class="sub">Recommended: round half up, as the invoices sent so far did</span></span></div>`,
      cell("Round half up", { sub: "Recommended", chev: true }),
      cell("Round half to even", { chev: true }),
      cell("Something else…", { chev: true }),
    ],
    { head: "Needs you", foot: "Any agent can ask you here. It also shows in that agent's chat." },
  ),
  { back: false },
);

const harnesses = phone(
  "Settings",
  grp([
    cell("Machines", { value: "3", chev: true }),
    cell("Harnesses", { sub: "Was Agents: the CLIs and models agents run on", value: "4", chev: true }),
    cell("Credentials", { chev: true }),
  ]) +
    grp(
      [
        cell("Claude Code", { sub: "Opus 5.5 · 2 machines", chev: true }),
        cell("Codex", { sub: "3 machines", chev: true }),
        cell("OpenCode", { sub: "1 machine", chev: true }),
        cell("Computer use", { sub: "Studio Mac", chev: true }),
      ],
      { head: "Harnesses", foot: "Agents live in a project. A harness is what one of their runs uses." },
    ),
);

export const phoneScreens = [
  {
    id: "chat",
    group: "iPhone · a project",
    name: "The project chat",
    small: "Members on top",
    why: `<b>New:</b> the project's members sit under its title, the Coordinator first (D14). The chat is still the
      Coordinator's: work starts here. A thread card now names its <b>agent</b> and who asked. Machine and harness names
      stay out of the chat.`,
    html: projectChat,
  },
  {
    id: "new-agent",
    group: "iPhone · a project",
    name: "The Coordinator starts an agent",
    small: "Visible at once",
    why: `An agent the Coordinator starts shows as a card in the chat, as a schedule does today, with its role and what
      wakes it. You can end it from the card (D11). There is no cap on agents a project (D16).`,
    html: newAgent,
  },
  {
    id: "agents",
    group: "iPhone · a project",
    name: "Agents",
    small: "From the members strip",
    why: `Every member with its role and state: working with a thread count, or idle. Ended agents and one-off
      threads with no agent (D8) have their own rows.`,
    html: agentsList,
  },
  {
    id: "agent",
    group: "iPhone · a project",
    name: "An agent's page",
    small: "Role, notes, where it runs",
    why: `Its threads, its notes (written by it only, D17), what it needs of a worker and its pin (D12), and its
      permissions (D11). Ending it removes its files; git keeps them.`,
    html: agentPage,
  },
  {
    id: "agent-chat",
    group: "iPhone · a project",
    name: "Talking to an agent",
    small: "Its mailbox",
    why: `You can message any agent (D3). Between threads it answers in a short turn from its notes (D9); work it
      agrees to becomes its own thread.`,
    html: agentChat,
  },
  {
    id: "review",
    group: "iPhone · a thread",
    name: "A thread ready for review",
    small: "The requester accepts",
    why: `The agent says the goal is met; whoever asked accepts or reopens it (D10). Here that is you. When the
      Coordinator asked, it accepts. The line above the card is the debrief: what the agent kept in its notes (D7).`,
    html: review,
  },
  {
    id: "outside",
    group: "iPhone · a thread",
    name: "Woken by CI",
    small: "Outside input",
    why: `An outside event reaches the agent's chat marked as outside input (D15). It can make the agent open a thread;
      it can never approve anything or stand for your word.`,
    html: outside,
  },
  {
    id: "inbox",
    group: "iPhone · elsewhere",
    name: "Inbox",
    small: "Asked by an agent",
    why: "Unchanged, except that a question now names the agent that asks, beside its project.",
    html: inbox,
  },
  {
    id: "harnesses",
    group: "iPhone · elsewhere",
    name: "Settings > Harnesses",
    small: "Was Agents",
    why: `Settings > Agents becomes <b>Harnesses</b> (D13): the CLIs and models. "Agent" now means a member of a
      project.`,
    html: harnesses,
  },
];
