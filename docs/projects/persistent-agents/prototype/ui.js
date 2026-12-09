// Small builders the screens share: a phone, a group of cells, a member's mark, chat lines and thread cards.

export const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);

export function phone(title, body, { sub = "", back = true, chat = false, right = "" } = {}) {
  const bar = `<div class="bar">${back ? '<span class="back">‹</span>' : ""}<span class="title">${esc(title)}${
    sub ? `<small>${esc(sub)}</small>` : ""
  }</span>${right}</div>`;
  return `<div class="phone">${bar}<div class="body${chat ? " chat" : ""}">${body}</div></div>`;
}

export function labelled(label, html) {
  return `<div><p class="label">${esc(label)}</p>${html}</div>`;
}

export function grp(cells, { head = "", foot = "" } = {}) {
  return `${head ? `<p class="grp-head">${esc(head)}</p>` : ""}<div class="grp">${cells.join("")}</div>${
    foot ? `<p class="grp-foot">${esc(foot)}</p>` : ""
  }`;
}

export function cell(title, { sub = "", value = "", icon = "", sw = null, chev = false, off = false, end = "" } = {}) {
  return `<div class="cell${off ? " off" : ""}">${icon}<span class="t">${esc(title)}${
    sub ? `<span class="sub">${esc(sub)}</span>` : ""
  }</span>${value ? `<span class="v">${esc(value)}</span>` : ""}${sw === null ? "" : `<span class="switch${sw ? " on" : ""}"></span>`}${end}${
    chev ? '<span class="chev">›</span>' : ""
  }</div>`;
}

// The members of the sample project. `co` is the coordinator.
export const AGENTS = {
  co: { name: "Coordinator", role: "Talks with you, starts agents and threads, merges into the integration branch" },
  bench: { name: "Benchmarker", role: "Measures performance on every branch the team asks about, on the same machine" },
  maint: { name: "Maintainer", role: "Keeps the legacy billing service healthy: watches CI, triages failures" },
  docs: { name: "Doc writer", role: "Keeps docs/ true to the code after each merged change" },
};

export function av(key, { size = "", live = false } = {}) {
  const a = AGENTS[key];
  const letter = key === "co" ? "✦" : a.name[0];
  return `<span class="av${size ? ` ${size}` : ""}${key === "co" ? " co" : ""}">${letter}${live ? '<span class="live"></span>' : ""}</span>`;
}

export const me = (text) => `<div class="me">${esc(text)}</div>`;

export const said = (key, text, note = "") =>
  `<div><div class="who">${av(key, { size: "sm" })}<b>${esc(AGENTS[key].name)}</b>${note ? ` · ${esc(note)}` : ""}</div><div class="ai">${text}</div></div>`;

export const tool = (text, cls = "") => `<div class="tool${cls ? ` ${cls}` : ""}">${text}</div>`;

export function card({ agent = "", title, line, chip = "", from = "", acts = [] }) {
  const owner = agent ? `${av(agent, { size: "sm" })}${esc(AGENTS[agent].name)}` : "No agent";
  return `<div class="card"><div class="top">${owner}${from ? ` · asked by ${esc(from)}` : ""}<span style="flex:1"></span>${chip}</div>
    <div class="ttl">${esc(title)}</div><div class="line">${esc(line)}</div>${
      acts.length ? `<div class="acts">${acts.map((a, i) => `<span class="btn${i === 0 ? " pri" : ""}">${esc(a)}</span>`).join("")}</div>` : ""
    }</div>`;
}

export const chip = (text, kind = "") => `<span class="chip${kind ? ` ${kind}` : ""}">${esc(text)}</span>`;

export function members(on = "co") {
  const m = (k, live) =>
    `<div class="m${k === on ? " on" : ""}">${av(k, { live })}<span>${esc(AGENTS[k].name.split(" ")[0])}</span></div>`;
  return `<div class="members">${m("co", false)}${m("bench", true)}${m("maint", false)}${m("docs", true)}<div class="m add"><span class="av">+</span><span>Agents</span></div></div>`;
}
