// The web app (and the desktop shell): the worker's page and the remote desktop in the page.
import { cell, grp, screen } from "./ui.js";

const side = (on) => `<div class="side">
  <h4>Projects</h4><div>Billing web</div><div>Landing</div>
  <h4>Workers</h4><div class="${on ? "on" : ""}">Studio Mac</div><div>build-box</div>
  <h4>Account</h4><div>Connections</div><div>Usage</div></div>`;

const win = (page) => `<div class="window"><div class="chrome"><i></i><i></i><i></i></div><div class="web">${side(true)}${page}</div></div>`;

const workerPage = win(`<div class="page">
  <h3>Studio Mac</h3><p class="note" style="margin:2px 0 0"><span class="dot"></span>Online · macOS 15.2 · arm64</p>
  <div class="cols"><div>
    <p class="grp-head">Remote desktop</p>
    <div class="grp" style="padding:10px">${screen({ tag: "Claude Code" })}
      <div class="cell" style="padding:12px 4px 2px"><span class="t">Claude Code is using the screen · Fix the login flow
      <span class="sub">Opening it watches; taking control pauses the agent</span></span><span class="btn pri">Open</span></div></div>
    ${grp([cell("Remote Desktop", { sw: true })], { foot: "Turning it on asks for your passkey." })}
  </div><div>
    ${grp([cell("Let Agents Use This Screen", { sub: "Computer use on the Mac itself", sw: true })], { head: "Computer use" })}
    ${grp([cell("Agent desktops", { value: "2 running", chev: true }), cell("Threads here", { value: "2", chev: true })], {
      head: "Agents",
    })}
    ${grp([cell("System", { value: "macOS 15.2" }), cell("Daemon", { value: "1.42.0" })], { head: "Details" })}
  </div></div></div>`);

const driving = `<div class="window" data-theme="dark"><div class="chrome"><i></i><i></i><i></i>
  <span style="flex:1;text-align:center;font-size:12px;color:var(--l2)">Studio Mac · Remote Desktop</span></div>
  <div class="overbar"><span class="pill">‹ Studio Mac</span><span class="pill"><span class="dot"></span>You control</span>
  <span class="sp"></span><span class="pill">60 fps · HEVC</span><span class="pill">🔊</span><span class="pill">⤢ Full Screen</span>
  <span class="pill">Hand Back</span></div>
  <div class="banner"><b>Claude Code is paused</b> until you hand back.</div>
  ${screen({ flat: true })}</div>`;

export const webScreens = [
  {
    id: "web-worker",
    group: "Web app · workers",
    name: "A worker's page",
    small: "Remote desktop on",
    why: `The web app's worker page (web-navigation) gets the same groups as the iPhone: the remote desktop with its
      switch and Open, Computer use, and Agent desktops. "Open screen" goes. The Mac and iPad apps draw the iPhone groups in
      their own layout.`,
    html: workerPage,
  },
  {
    id: "web-drive",
    group: "Web app · workers",
    name: "Driving in the browser",
    small: "Keyboard and mouse",
    why: `Open fills the page with the picture. Keys and the mouse go straight to the Mac while you control it, held
      keys included (D12); the browser's own shortcuts stay with the browser unless Full Screen is on. The line shows
      the frame rate and codec the browser took (D13). Escape leaves full screen first, then the page.`,
    html: driving,
  },
];
