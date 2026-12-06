import { D } from "./data.js";
import { bar, dot, esc, group, icon, meter, project, row, worker } from "./ui.js";

// Workers: every computer connected to the broker, its hardware and system, its role and notes, and adding one.
function roleName(id) {
  return D.roles.find((r) => r.id === id).name;
}

function statusLine(w) {
  if (!w.online) return `Offline · last seen ${w.seen}`;
  return w.activity === "work" ? `Working · ${w.running} running` : "Idle";
}

function workerList(sel) {
  const item = (w) => `
    <a href="#/workers/${w.id}" class="conv ${w.id === sel ? "on" : ""}">
      ${dot(w)}
      <span class="conv-t"><b>${esc(w.name)}</b><span>${roleName(w.role)} · ${esc(w.os)} · ${statusLine(w)}</span></span>
      <span class="env">${w.env}</span>
    </a>`;
  const p = D.pendingWorker;
  return `<aside class="clist wide">
    <h3>Waiting for you</h3>
    <div class="conv pending">
      <span class="dot off"></span>
      <span class="conv-t"><b>${esc(p.name)}</b><span>${esc(p.os)} · ${esc(p.arch)} · asks to join</span></span>
      <button class="btn pri small">Approve</button>
    </div>
    <h3>Connected <span class="n">${D.workers.filter((w) => w.online).length} of ${D.workers.length}</span></h3>
    ${D.workers.map(item).join("")}
  </aside>`;
}

function stat(label, value, load) {
  return `<div class="stat"><span>${label}</span><b>${esc(value)}</b>${meter(load)}<i>${load}% in use</i></div>`;
}

const chipRow = (xs, empty) =>
  xs.length ? xs.map((x) => `<span class="chip">${esc(x)}</span>`).join("") : `<span class="l3">${empty}</span>`;

function workerDetail(w) {
  const roles = D.roles
    .map(
      (r) => `<label class="role ${r.id === w.role ? "on" : ""}">
        <input type="radio" name="role" ${r.id === w.role ? "checked" : ""} ${w.role === "capability" ? "disabled" : ""} />
        <b>${r.name}</b><span>${r.what}</span></label>`,
    )
    .join("");
  const hosted = w.hosts.map((id) => project(id).name);
  return `<section class="det">
    <a class="back only-narrow" href="#/workers">${icon("chevR", "flip")}Workers</a>
    <div class="det-h">
      <span class="face big">${icon("worker")}</span>
      <div><h2>${esc(w.name)}</h2><p>${dot(w)}${statusLine(w)} · ${w.env}</p></div>
      <span class="grow"></span>
      <button class="btn">${icon("code")}Open VS Code</button>
      ${w.role === "computer" ? '<button class="btn">Open screen</button>' : ""}
    </div>

    <section class="grp"><h3>Description</h3>
      <textarea class="note" rows="2" aria-label="Description">${esc(w.description)}</textarea>
      <p class="hint">The coordinator reads this when it picks a worker for a thread.</p>
    </section>

    <section class="grp"><h3>Role</h3><div class="roles">${roles}</div></section>

    <section class="grp"><h3>Hardware</h3>
      <div class="stats">
        ${stat("Processor", w.cpu, w.cpuLoad)}${stat("Memory", w.mem, w.memLoad)}
        ${stat("Disk", w.disk, w.diskLoad)}${stat("Graphics", w.gpu, w.gpuLoad)}
      </div>
    </section>

    ${group(
      "System",
      row("Operating system", esc(w.os)) +
        row("Architecture", esc(w.arch)) +
        row("Daemon", `${esc(w.daemon)}${w.daemon === "0.42.0" ? "" : " · update waiting"}`) +
        row("Sandbox for scripts", w.sandbox ? "Yes" : "No") +
        row("Environment", w.env) +
        row("Last seen", esc(w.seen)),
    )}

    <section class="grp"><h3>Agents installed</h3><div class="chips">${chipRow(w.harnesses, "None: this worker runs no agents")}</div></section>
    <section class="grp"><h3>AI sign-ins on this worker</h3>
      <div class="chips">${chipRow(w.signins, "Not signed in to any")}</div>
      <p class="hint">A sign-in stays on the worker. The broker only reads how much of it is used.</p>
    </section>
    <section class="grp"><h3>Labels</h3>
      <div class="chips">${chipRow(w.labels, "No labels")}<button class="chip add">${icon("plus")}Add label</button></div>
    </section>
    <section class="grp"><h3>Projects it coordinates</h3><div class="chips">${chipRow(hosted, "None")}</div></section>

    <div class="acts"><button class="btn danger">Remove worker</button></div>
  </section>`;
}

export const workersView = (id) => {
  const w = worker(id);
  const add = `<a class="btn pri" href="#/workers/new">${icon("plus")}Add worker</a>`;
  return `${bar("Workers", "Every computer connected to your broker", add)}
    <div class="split ${w ? "has-sel" : ""}">
      ${workerList(w?.id)}
      ${w ? workerDetail(w) : '<section class="det empty"><p>Pick a worker to see its hardware, role and notes.</p></section>'}
    </div>`;
};

/** The sheet that onboards a worker: describe it, run one command on it, approve it. */
export const addWorkerView = () => `
  <div class="scrim" data-act="close">
    <div class="sheet" role="dialog" aria-label="Add worker">
      <header><h2>Add worker</h2><a class="ib" href="#/workers" aria-label="Close">${icon("close")}</a></header>
      <ol class="steps">
        <li><b>1. Describe it</b>
          <div class="form">
            <label>Name<input value="render-node-02" /></label>
            <label>Environment
              <div class="seg small"><a class="on">dev</a><a>staging</a><a>prod</a></div></label>
            <label class="full">Role
              <div class="seg small">${D.roles.map((r, i) => `<a class="${i === 0 ? "on" : ""}">${r.name}</a>`).join("")}</div>
            </label>
            <label class="full">Description<input placeholder="What is this computer good for?" /></label>
          </div>
        </li>
        <li><b>2. Run this on the computer</b>
          <div class="seg small"><a class="on">macOS and Linux</a><a>Windows</a></div>
          <div class="cmd"><code>curl -fsSL https://broker.example.com/v1/install.sh | sh -s -- K7QF-2MXD#9c41e0</code>
            <button class="ib" aria-label="Copy">${icon("copy")}</button></div>
          <p class="hint">The code works once and for 10 minutes. No admin rights are needed.</p>
        </li>
        <li><b>3. Approve it</b>
          <div class="wait"><span class="spin"></span>Waiting for the computer to connect…</div>
          <p class="hint">Its hardware and system are read when it connects. You approve it here or in the Inbox.</p>
        </li>
      </ol>
    </div>
  </div>`;
