import { D } from "./data.js";
import { S, bar, dot, esc, group, icon, projectTabs, row, seg, worker } from "./ui.js";

// Project > Artifacts: the project's files in VS Code running on a worker, and the assets in its bucket.
function ideWorkers(p) {
  const ids = new Set([p.host, ...(D.agents[p.id] ?? []).map((a) => a.worker)]);
  return D.workers.filter((w) => ids.has(w.id));
}

function editorBody(name) {
  const parts = D.files.body[name] ?? [["c", `// ${name}\n// Pick Hero.tsx to see a file an agent is editing.\n`]];
  const text = parts.map(([k, t]) => `<span class="tk-${k}">${esc(t)}</span>`).join("");
  const lines = parts.map(([, t]) => t).join("").split("\n").length;
  const nums = Array.from({ length: lines }, (_, i) => i + 1).join("\n");
  return `<pre class="nums">${nums}</pre><pre class="code">${text}</pre>`;
}

function filesView(p) {
  const ws = ideWorkers(p);
  const w = worker(S.ide) && ws.some((x) => x.id === S.ide) ? worker(S.ide) : ws[0];
  const agent = (D.agents[p.id] ?? []).find((a) => a.worker === w.id);
  const tree = D.files.tree
    .map((f) =>
      f.dir
        ? `<div class="tree-d" style="padding-left:${10 + f.depth * 14}px">${icon("chevD")}${esc(f.path)}</div>`
        : `<button class="tree-f ${S.file === f.path ? "on" : ""}" data-act="file" data-id="${f.path}"
            style="padding-left:${24 + f.depth * 14}px">${icon("file")}<span>${esc(f.path)}</span>
            ${f.mark ? `<i>${f.mark}</i>` : ""}</button>`,
    )
    .join("");
  return `<div class="ide-top">
      <span class="lbl">VS Code on</span>
      ${ws
        .map(
          (x) => `<button class="pick ${x.id === w.id ? "on" : ""}" data-act="ide" data-id="${x.id}">
            ${dot(x)}${esc(x.name)}</button>`,
        )
        .join("")}
      <span class="grow"></span>
      <span class="lbl">Runs on the worker. Files are not copied to the broker.</span>
      <button class="btn">Open in a new tab</button>
    </div>
    <div class="ide">
      <nav class="ide-act">${icon("file")}${icon("search")}${icon("git")}${icon("term")}</nav>
      <div class="ide-tree"><h4>Explorer · ${esc(p.id)}</h4>${tree}</div>
      <div class="ide-main">
        <div class="ide-tabs"><span class="on">${esc(S.file)}</span><span>Pricing.tsx</span></div>
        <div class="ide-ed">${editorBody(S.file)}</div>
        <div class="ide-term"><b>Terminal</b><code>$ pnpm --filter landing build
✓ built in 2.31s</code></div>
      </div>
      <footer class="ide-status">
        <span>${icon("git")}thread/${agent ? agent.id : "main"}</span>
        <span>3 changed · 1 new</span>
        <span class="grow"></span>
        <span>${agent ? `${esc(agent.title)} is editing` : "No agent is editing"}</span>
        <span>${esc(w.name)} · ${esc(w.os)}</span>
      </footer>
    </div>`;
}

const madeBy = (id) => (D.agents.landing.find((a) => a.id === id) ?? {}).title ?? id;

function assetsView(p) {
  const sel = D.assets.find((a) => a.id === S.asset) ?? D.assets[0];
  const tile = (a, i) => `
    <button class="asset ${a.id === sel.id ? "on" : ""}" data-act="asset" data-id="${a.id}">
      <span class="art art-${i % 4}">${a.kind === "video" ? icon("play") : ""}</span>
      <b>${esc(a.name)}</b><span>${esc(a.size)} · ${esc(a.at)}</span>
    </button>`;
  return `<div class="assets">
    <div class="assets-main">
      <div class="ide-top">
        <span class="lbl">Bucket</span><code class="path">s3://assets/projects/${esc(p.id)}/</code>
        <span class="grow"></span>
        <div class="seg small"><a class="on">All</a><a>Images</a><a>Video</a></div>
        <button class="btn">Upload</button>
      </div>
      <div class="asset-grid">${D.assets.map(tile).join("")}</div>
    </div>
    <aside class="asset-det">
      <span class="art big art-${D.assets.indexOf(sel) % 4}">${sel.kind === "video" ? icon("play") : ""}</span>
      <h2>${esc(sel.name)}</h2>
      ${group(
        "",
        row("Kind", sel.kind === "video" ? "Video" : "Image") +
          row("Size", esc(sel.size)) +
          row("Dimensions", esc(sel.dims)) +
          row("Made by", esc(madeBy(sel.by))) +
          row("Added", esc(sel.at)),
      )}
      <div class="acts">
        <button class="btn pri">Download</button>
        <button class="btn">Copy link</button>
        <button class="btn">Send to chat</button>
      </div>
    </aside>
  </div>`;
}

export const artifactsView = (p, tab = "files") => {
  const tabs = projectTabs(p, "artifacts");
  const sub = seg(
    [
      { id: "files", label: "Files", to: `#/p/${p.id}/artifacts/files` },
      { id: "assets", label: `Assets · ${D.assets.length}`, to: `#/p/${p.id}/artifacts/assets` },
    ],
    tab,
  );
  return `${bar(p.name, p.env, tabs)}
    <div class="art-page"><div class="art-sub">${sub}</div>${tab === "assets" ? assetsView(p) : filesView(p)}</div>`;
};
