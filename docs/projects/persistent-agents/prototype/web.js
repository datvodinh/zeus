// The web app (and the desktop shell): the project with its members beside the chat, and an agent's page.
import { AGENTS, av, card, cell, chip, esc, grp, me, said, tool } from "./ui.js";

const side = (on) => `<div class="side">
  <h4>Projects</h4><div class="${on === "chat" ? "on" : ""}">Billing web</div><div>Landing</div>
  <h4>Workers</h4><div>Studio Mac</div><div>build-box</div>
  <h4>Account</h4><div>Connections</div><div>Usage</div><div>Settings</div></div>`;

const win = (page, on = "chat") =>
  `<div class="window"><div class="chrome"><i></i><i></i><i></i></div><div class="web">${side(on)}${page}</div></div>`;

const member = (k, sub, on = false, live = false) =>
  `<div class="cell"${on ? ' style="background:var(--bg4)"' : ""}>${av(k, { live })}<span class="t">${esc(AGENTS[k].name)}<span class="sub">${esc(sub)}</span></span></div>`;

const projectPage = win(`<div class="page"><h3>Billing web</h3>
  <div class="cols"><div class="stack">
    ${me("Is the new parser faster than the old one?")}
    ${said("co", "I asked Benchmarker to measure the <b>parser-v2</b> branch against main, on the same machine as the last runs.")}
    ${card({ agent: "bench", title: "Benchmark branch parser-v2", line: "Step 2 of 4 · warming the cache", chip: chip("Working"), from: "Coordinator" })}
    ${tool(`${av("maint", { size: "sm" })}<span><b>Maintainer</b> opened a thread: Fix failing invoice rounding test · woken by CI</span>`)}
    <div class="input">Message the Coordinator</div>
  </div><div>
    <p class="grp-head">Members</p>
    <div class="grp">
      ${member("co", "Talks with you", true)}
      ${member("bench", "1 thread · Benchmark branch parser-v2", false, true)}
      ${member("maint", "1 thread · Fix failing invoice rounding test", false, true)}
      ${member("docs", "Idle")}
    </div>
    <p class="grp-foot">Open a member to see its role, notes and threads, or to talk to it.</p>
    ${grp([cell("Threads with no agent", { value: "3", chev: true }), cell("Ended agents", { value: "2", chev: true })])}
  </div></div></div>`);

const notes = `bench/notes/same-machine.md
  Compare only runs from build-box: the Mac numbers
  are 30% off and drift with heat.

bench/notes/csv-export.md
  1M rows: main 4.1 s, writer branch 2.7 s,
  parser-v2 2.5 s. Parsing is not the bottleneck.`;

const agentPage = win(`<div class="page">
  <div style="display:flex;gap:14px;align-items:center">${av("bench", { size: "big" })}<div><h3>Benchmarker</h3>
  <p class="note" style="margin:2px 0 0"><span class="dot"></span>Working · 1 thread · started by the Coordinator on 3 Dec</p></div>
  <span style="flex:1"></span><span class="btn pri">Message</span><span class="btn">End Agent</span></div>
  <div class="cols"><div>
    <p class="grp-head">Role</p><div class="grp"><div class="cell"><span class="t">${esc(AGENTS.bench.role)}.
      Report numbers with the machine they came from; never compare runs from two machines.</span></div></div>
    <p class="grp-head">Notes · only Benchmarker writes them</p><div class="grp"><div class="pre">${esc(notes)}</div></div>
    ${grp(
      [
        cell("Benchmark branch parser-v2", { sub: "Asked by the Coordinator · working", chev: true }),
        cell("CSV export, again", { sub: "Asked by you · ready for review", chev: true }),
        cell("Benchmark the CSV export", { sub: "Asked by you · done", chev: true }),
      ],
      { head: "Threads" },
    )}
  </div><div>
    ${grp([cell("Needs", { value: "Linux · 32 GB" }), cell("Pinned to", { sub: "Results only compare on one machine", value: "build-box" })], {
      head: "Where it runs",
    })}
    ${grp([cell("Start and end agents", { sw: false }), cell("Merge pull requests", { sw: false }), cell("Schedules", { sw: false })], {
      head: "Permissions",
      foot: "Granted by the Coordinator or you. A message never grants one.",
    })}
    ${grp([cell("Wakes on", { sub: "Messages, and threads asked of it" })], { head: "Mailbox" })}
    ${grp([cell("Files", { sub: ".zeus/agents/benchmarker/", chev: true })], { head: "In the repository" })}
  </div></div></div>`);

export const webScreens = [
  {
    id: "web-project",
    group: "Web app",
    name: "A project",
    small: "Members beside the chat",
    why: `On a wide window the members are a column beside the Coordinator's chat, each with what it is doing. What
      other agents do shows in the chat as one quiet line.`,
    html: projectPage,
  },
  {
    id: "web-agent",
    group: "Web app",
    name: "An agent's page",
    small: "Role and notes in full",
    why: `The same groups as the iPhone, with the role and the notes in full. The files row opens them in the
      repository, where they live (D17).`,
    html: agentPage,
  },
];
