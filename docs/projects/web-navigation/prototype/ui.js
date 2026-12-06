import { D } from "./data.js";

// Small helpers every view uses: icons, escaping, shared parts. Each view file exports its own view.
export const S = { theme: "dark", asset: "a1", file: "Hero.tsx", ide: "mac-studio", sheet: null, side: false };

const PATHS = {
  chat: "M4 5h16v11H9l-5 4z",
  folder: "M3 6h6l2 2h10v11H3z",
  worker: "M4 5h16v10H4zM9 19h6M12 15v4",
  plug: "M9 3v5M15 3v5M6 8h12v3a6 6 0 0 1-12 0zM12 17v4",
  chart: "M5 20V10M12 20V4M19 20v-7",
  inbox: "M3 13l3-8h12l3 8v6H3zM3 13h5l1 3h6l1-3h5",
  plus: "M12 5v14M5 12h14",
  chevR: "M9 6l6 6-6 6",
  chevD: "M6 9l6 6 6-6",
  search: "M11 4a7 7 0 1 0 0 14a7 7 0 0 0 0-14zM20 20l-4-4",
  file: "M6 3h8l4 4v14H6zM14 3v4h4",
  image: "M3 5h18v14H3zM3 16l5-5 4 4 3-3 6 6",
  play: "M8 5l11 7-11 7z",
  copy: "M8 8h12v12H8zM4 16V4h12",
  send: "M12 19V5M6 11l6-6 6 6",
  menu: "M4 7h16M4 12h16M4 17h16",
  git: "M6 4v16M6 8a6 6 0 0 0 6 6h2M18 14a2 2 0 1 0 0 4a2 2 0 0 0 0-4z",
  term: "M4 5h16v14H4zM7 9l3 3-3 3M12 15h5",
  sun: "M12 8a4 4 0 1 0 0 8a4 4 0 0 0 0-8zM12 2v3M12 19v3M2 12h3M19 12h3M5 5l2 2M17 17l2 2M19 5l-2 2M7 17l-2 2",
  close: "M6 6l12 12M18 6L6 18",
  code: "M8 7l-5 5 5 5M16 7l5 5-5 5",
  clock: "M12 4a8 8 0 1 0 0 16a8 8 0 0 0 0-16zM12 8v4l3 2",
  // Project icons: keys from design/icons.json.
  globe: "M12 3a9 9 0 1 0 0 18a9 9 0 0 0 0-18zM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18",
  box: "M12 3l8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9",
  bolt: "M13 3L5 13h6l-1 8 8-10h-6z",
};

export function icon(name, cls = "") {
  return `<svg class="i ${cls}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"
    stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${PATHS[name]}"/></svg>`;
}

export function esc(s) {
  return String(s).replaceAll(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);
}

export function project(id) {
  return D.projects.find((p) => p.id === id) ?? D.projects[0];
}

export function worker(id) {
  return D.workers.find((w) => w.id === id);
}

/** A presence dot: full for working, ring for idle, faint for off. Monochrome, like the apps. */
export function dot(w) {
  return `<span class="dot ${w.online ? w.activity : "off"}"></span>`;
}

export function meter(pct) {
  return `<span class="meter"><i style="width:${pct}%"></i></span>`;
}

/** The page's top bar: a title, an optional second line and actions on the right. */
export function bar(title, sub = "", actions = "") {
  return `<header class="bar">
    <button class="ib only-narrow" data-act="side" aria-label="Menu">${icon("menu")}</button>
    <div class="bar-t"><b>${esc(title)}</b>${sub ? `<span>${esc(sub)}</span>` : ""}</div>
    <div class="bar-a">${actions}</div>
  </header>`;
}

/** A segmented control of links. */
export function seg(items, on) {
  return `<div class="seg">${items
    .map((x) => `<a href="${x.to}" class="${x.id === on ? "on" : ""}">${x.label}</a>`)
    .join("")}</div>`;
}

export function group(title, rows) {
  return `<section class="grp">${title ? `<h3>${title}</h3>` : ""}<div class="rows">${rows}</div></section>`;
}

export function row(label, value, extra = "") {
  return `<div class="row"><span>${label}</span><span class="v">${value}</span>${extra}</div>`;
}

export function composer(placeholder, model) {
  return `<div class="composer">
    <button class="ib" aria-label="Attach">${icon("plus")}</button>
    <input placeholder="${esc(placeholder)}" aria-label="${esc(placeholder)}" />
    <span class="capsule">${esc(model)}</span>
    <button class="ib send" aria-label="Send">${icon("send")}</button>
  </div>`;
}

/** The three views of a project, as the bar's segmented control. */
export function projectTabs(p, on) {
  return seg(
    [
      { id: "chat", label: "Chat", to: `#/p/${p.id}/chat` },
      { id: "artifacts", label: "Artifacts", to: `#/p/${p.id}/artifacts` },
      { id: "schedules", label: "Schedules", to: `#/p/${p.id}/schedules` },
    ],
    on,
  );
}
