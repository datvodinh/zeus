import { D } from "./data.js";
import { bar, composer, esc, group, icon, projectTabs } from "./ui.js";

// Project > Chat: the coordinator's chat, and beside it one chat per agent working in the project.
// No worker or harness name appears here (contract section 7): an agent is known by its task.
const STATE = { working: "Working", needs_you: "Needs you", review_ready: "Review ready", done: "Done" };

function agentsOf(p) {
  return D.agents[p.id] ?? [];
}

function initialsOf(words) {
  return words
    .split(" ")
    .map((w) => w[0])
    .join("")
    .slice(0, 2)
    .toUpperCase();
}

const convRow = (to, on, face, name, line, needs) => `
  <a href="${to}" class="conv ${on ? "on" : ""}">
    <span class="face">${face}</span>
    <span class="conv-t"><b>${esc(name)}</b><span>${esc(line)}</span></span>
    ${needs ? '<span class="badge">1</span>' : ""}
  </a>`;

/** The list beside the chat: the coordinator first, then every agent. */
function chatList(p, sel) {
  const a = agentsOf(p);
  return `<aside class="clist">
    <h3>Coordinator</h3>
    ${convRow(`#/p/${p.id}/chat/coordinator`, !sel || sel === "coordinator", "Co", "Coordinator", "Plans and starts the work", false)}
    <h3>Agents <span class="n">${a.length}</span></h3>
    ${a
      .map((x) =>
        convRow(`#/p/${p.id}/chat/${x.id}`, sel === x.id, initialsOf(x.title), x.title, x.line, x.state === "needs_you"),
      )
      .join("")}
    <p class="hint">An agent appears here when the coordinator starts it. Open one to talk to it directly.</p>
  </aside>`;
}

function tag(p, id) {
  const x = agentsOf(p).find((a) => a.id === id);
  return `<a class="tag ${x.state}" href="#/p/${p.id}/chat/${x.id}">${esc(x.title)}<i>${STATE[x.state]}</i></a>`;
}

function coordinatorFeed(p) {
  const out = D.coordinatorFeed.map((m) => {
    if (m.from === "you") return `<div class="msg you"><p>${esc(m.text)}</p></div>`;
    if (m.from === "coord") {
      const tags = (m.tags ?? []).map((t) => tag(p, t)).join("");
      return `<div class="msg"><p>${esc(m.text)}</p><div class="tags">${tags}</div></div>`;
    }
    const x = agentsOf(p).find((a) => a.id === m.agent) ?? agentsOf(D.projects[0])[0];
    if (m.from === "question") {
      return `<div class="question">
        <span class="from">${esc(x.title)} asks</span>
        <p>${esc(m.text)}</p>
        ${m.options.map((o, i) => `<button class="opt ${i === 0 ? "rec" : ""}">${esc(o)}</button>`).join("")}
      </div>`;
    }
    return `<div class="msg"><span class="from">${esc(x.title)}</span><p>${esc(m.text)}</p></div>`;
  });
  return out.join("");
}

function agentFeed() {
  return D.agentFeed
    .map((m) => {
      if (m.from === "you") return `<div class="msg you"><p>${esc(m.text)}</p></div>`;
      if (m.from === "tool") return `<div class="tool">${icon("term")}<code>${esc(m.text)}</code></div>`;
      return `<div class="msg"><p>${esc(m.text)}</p></div>`;
    })
    .join("");
}

export const chatView = (p, agentId) => {
  const x = agentsOf(p).find((a) => a.id === agentId);
  const tabs = projectTabs(p, "chat");
  const head = x
    ? `<div class="chat-h">
        <a class="ib only-narrow" href="#/p/${p.id}/chat" aria-label="Back">${icon("chevR", "flip")}</a>
        <span class="face">${initialsOf(x.title)}</span>
        <div class="conv-t"><b>${esc(x.title)}</b><span>${esc(x.line)}</span></div>
        <a class="btn" href="#/p/${p.id}/artifacts">${icon("code")}Open its files</a>
      </div>`
    : `<div class="chat-h">
        <a class="ib only-narrow" href="#/p/${p.id}/chat" aria-label="Back">${icon("chevR", "flip")}</a>
        <span class="face">Co</span>
        <div class="conv-t"><b>Coordinator</b><span>Turns what you ask into agents and reports back</span></div>
      </div>`;
  const body = x
    ? agentFeed() + composer("Message this agent", x.model)
    : coordinatorFeed(p) + composer("Ask the coordinator", "Fable 5.2");
  return `${bar(p.name, p.env, tabs)}
    <div class="split ${agentId ? "has-sel" : ""}">
      ${chatList(p, agentId)}
      <section class="chat">${head}<div class="feed">${body}</div></section>
    </div>`;
};

/** Project > Schedules: what runs by itself in this project, and when. */
export const schedulesView = (p) => {
  const list = D.schedules[p.id] ?? [];
  const rows = list
    .map(
      (x) => `<div class="row"><span class="conv-t"><b>${esc(x.name)}</b><span>${esc(x.when)} · last: ${esc(x.last)}</span></span>
        <span class="v">Next ${esc(x.next)}</span><button class="btn small">${x.paused ? "Resume" : "Pause"}</button></div>`,
    )
    .join("");
  const add = `<button class="btn pri">${icon("plus")}New schedule</button>`;
  return `${bar(p.name, p.env, projectTabs(p, "schedules") + add)}
    <div class="split has-sel"><section class="det">
      ${list.length ? group("Schedules", rows) : '<p class="hint">Nothing is scheduled in this project.</p>'}
      <p class="hint">A schedule starts an agent or a script at its time. You can also ask the coordinator to make one.</p>
    </section></div>`;
};
