import { D } from "./data.js";
import { chatView, schedulesView } from "./project.js";
import { artifactsView } from "./artifacts.js";
import { workersView, addWorkerView } from "./workers.js";
import { connectionsView } from "./connections.js";
import { accountView, inboxView } from "./account.js";
import { S, esc, icon, meter, project } from "./ui.js";

// The shell: the sidebar with its four sections, the hash router and the few clicks that change local state.
function sidebar(path) {
  const seg = path.split("/");
  const openId = seg[1] === "p" ? seg[2] : null;
  const link = (to, ic, label, extra = "", on = path.startsWith(to.slice(1))) =>
    `<a href="${to}" class="${on ? "on" : ""}">${icon(ic)}<span>${label}</span>${extra}</a>`;
  const projects = D.projects
    .map((p) => {
      const open = p.id === openId;
      const kids = open
        ? link(`#/p/${p.id}/chat`, "chat", "Chat", "", seg[3] === "chat") +
          link(`#/p/${p.id}/artifacts`, "folder", "Artifacts", "", seg[3] === "artifacts") +
          link(`#/p/${p.id}/schedules`, "clock", "Schedules", "", seg[3] === "schedules")
        : "";
      return `<a href="#/p/${p.id}/chat" class="proj">${icon(p.icon)}<span>${esc(p.name)}</span>
          ${p.needs ? `<span class="badge">${p.needs}</span>` : ""}${icon(open ? "chevD" : "chevR", "chev")}</a>
        <div class="kids">${kids}</div>`;
    })
    .join("");
  const online = D.workers.filter((w) => w.online).length;
  const top = D.usage.meters[0];
  return `<nav class="side ${S.side ? "open" : ""}" aria-label="Sidebar">
    <button class="search">${icon("search")}<span>Search</span><kbd>⌘K</kbd></button>
    ${link("#/inbox", "inbox", "Inbox", '<span class="badge">2</span>')}

    <h4>Projects <button class="ib" aria-label="New project">${icon("plus")}</button></h4>
    ${projects}

    <h4>Workers <a class="ib" href="#/workers/new" aria-label="Add worker">${icon("plus")}</a></h4>
    ${link("#/workers", "worker", "Workers", `<span class="n">${online} of ${D.workers.length} online</span>`)}

    <h4>Connections</h4>
    ${link("#/connections", "plug", "Connections", `<span class="n">${D.connections.length}</span>`)}

    <span class="grow"></span>
    <a href="#/account/usage" class="usage ${path.startsWith("/account") ? "on" : ""}">
      <span class="usage-t"><b>Usage</b><span>${top.used}% · ${esc(top.reset)}</span></span>
      ${meter(top.used)}
    </a>
    <a href="#/account/general" class="me">
      <span class="face">${D.me.initials}</span><span>${esc(D.me.name)}</span>
      <button class="ib" data-act="theme" data-id="${S.theme === "dark" ? "light" : "dark"}" aria-label="Switch dark and light">
        ${icon("sun")}</button>
    </a>
  </nav>`;
}

function view(path) {
  const s = path.split("/");
  if (s[1] === "p") {
    const p = project(s[2]);
    if (s[3] === "schedules") return schedulesView(p);
    return s[3] === "artifacts" ? artifactsView(p, s[4]) : chatView(p, s[4]);
  }
  if (s[1] === "workers") return workersView(s[2] === "new" ? D.workers[0].id : (s[2] ?? D.workers[0].id), s[2]);
  if (s[1] === "connections") return connectionsView(s[2] ?? D.connections[0].id);
  if (s[1] === "account") return accountView(s[2]);
  if (s[1] === "inbox") return inboxView();
  return chatView(D.projects[0]);
}

function render() {
  const path = location.hash.slice(1) || "/p/landing/chat";
  document.documentElement.dataset.theme = S.theme;
  const sheet = path === "/workers/new" ? addWorkerView() : "";
  document.getElementById("app").innerHTML =
    `${sidebar(path)}<main class="main">${view(path)}</main>${sheet}` +
    (S.side ? '<div class="scrim side-scrim" data-act="side"></div>' : "");
}

document.addEventListener("click", (e) => {
  const t = e.target.closest("[data-act]");
  if (!t) return;
  const { act, id } = t.dataset;
  if (act === "close") {
    if (e.target !== t) return;
    location.hash = "#/workers";
    return;
  }
  e.preventDefault();
  if (act === "theme") S.theme = id === "system" ? "dark" : id;
  if (act === "file") S.file = id;
  if (act === "ide") S.ide = id;
  if (act === "asset") S.asset = id;
  if (act === "side") S.side = !S.side;
  render();
});
window.addEventListener("hashchange", () => {
  S.side = false;
  render();
});
render();
