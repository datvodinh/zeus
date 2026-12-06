import { D } from "./data.js";
import { bar, esc, group, icon, row } from "./ui.js";

// Connections: each outside system the agents may reach, as a group of secrets with a description.
function connectionList(sel) {
  const groups = [...new Set(D.connections.map((c) => c.group))];
  const item = (c) => `
    <a href="#/connections/${c.id}" class="conv ${c.id === sel ? "on" : ""}">
      <span class="face">${esc(c.name.slice(0, 2))}</span>
      <span class="conv-t"><b>${esc(c.name)}</b><span>${esc(c.usedBy)} · used ${esc(c.last)}</span></span>
    </a>`;
  return `<aside class="clist wide">${groups
    .map((g) => `<h3>${g}</h3>${D.connections.filter((c) => c.group === g).map(item).join("")}`)
    .join("")}</aside>`;
}

function connectionDetail(c) {
  const keys = c.keys
    .map((k) =>
      /^[A-Z0-9_]+$/.test(k)
        ? row(`<code>${esc(k)}</code>`, "••••••••••••", '<button class="btn small">Replace</button>')
        : row(esc(k), "", '<button class="btn small">Sign in again</button>'),
    )
    .join("");
  const envs = ["dev", "staging", "prod"]
    .map((e) => `<label class="check"><input type="checkbox" ${c.envs.includes(e) ? "checked" : ""} />${e}</label>`)
    .join("");
  return `<section class="det">
    <a class="back only-narrow" href="#/connections">${icon("chevR", "flip")}Connections</a>
    <div class="det-h">
      <span class="face big">${esc(c.name.slice(0, 2))}</span>
      <div><h2>${esc(c.name)}</h2><p>${esc(c.group)} · used ${esc(c.last)}</p></div>
    </div>
    <section class="grp"><h3>What it is for</h3>
      <textarea class="note" rows="2" aria-label="Description">${esc(c.what)}</textarea>
      <p class="hint">Agents see this description, never the values.</p>
    </section>
    ${group("Values", keys + '<div class="row"><button class="chip add">' + icon("plus") + "Add a value</button></div>")}
    <section class="grp"><h3>Where it may be used</h3>
      <div class="rows">
        <div class="row"><span>Environments</span><span class="v checks">${envs}</span></div>
        ${row("Workers", "All workers")}
        ${row("Used by", esc(c.usedBy))}
      </div>
    </section>
    <div class="acts"><button class="btn danger">Remove connection</button></div>
  </section>`;
}

export const connectionsView = (id) => {
  const c = D.connections.find((x) => x.id === id);
  const add = `<button class="btn pri">${icon("plus")}Add connection</button>`;
  return `${bar("Connections", "The outside systems your agents may reach", add)}
    <div class="split ${c ? "has-sel" : ""}">
      ${connectionList(c?.id)}
      ${c ? connectionDetail(c) : '<section class="det empty"><p>Pick a connection to see its values and where it may be used.</p></section>'}
    </div>`;
};
