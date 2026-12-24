// The worker's page, wide and on the iPhone, over one state: a change in one shows in the other.
import { button, cell, dots, esc, grp, phone, pick, sheet, toggle } from "./ui.js";

export const state = {
  editor: "off",
  desktops: true,
  idle: "10",
  outside: false,
  checkouts: [{ repo: "acme/web", path: "/home/me/src/web" }],
  // asking is the change that waits for the passkey, adding the Add Checkout sheet with its words so far.
  asking: null,
  adding: null,
  applying: "",
};

export const editors = [["off", "Off"], ["code-server", "code-server"], ["code", "VS Code"]];
const idles = [["5", "After 5 min"], ["10", "After 10 min"], ["30", "After 30 min"], ["60", "After 1 hour"]];

/** The rows this project adds. */
export function settingsGroup(s = state) {
  return grp("Settings", [
    cell("Editor", { end: s.applying === "editor" ? dots : pick("Editor", s.editor, editors, "editor") }),
    cell("Agent Desktops", { end: s.applying === "desktops" ? dots : toggle("Agent Desktops", s.desktops, "desktops") }),
    cell("Close Idle Sessions", { end: pick("Close Idle Sessions", s.idle, idles, "idle") }),
  ]);
}

export const checkoutsGroup = (s = state) =>
  grp("Checkouts", [
    ...s.checkouts.map((c, i) =>
      cell(c.repo, { sub: c.path, mono: true, end: `<button type="button" class="x" data-act="drop:${i}" aria-label="Remove ${esc(c.repo)}">×</button>` }),
    ),
    cell("Add Checkout…", { act: "add" }),
  ]);

const access = () =>
  grp("Access", [
    cell("Runs Threads", { end: toggle("Runs Threads", true) }),
    cell("Agents", { value: "Claude Code, Codex" }),
  ]);

const scripts = (s = state) =>
  grp("Scripts", [
    cell("Sandbox", { value: "Available" }),
    cell("Run Outside the Sandbox", { end: toggle("Run Outside the Sandbox", s.outside, "outside") }),
  ]);

const system = (s = state) =>
  grp("System", [
    cell("Operating System", { value: "Linux · amd64" }),
    cell("Daemon", { value: "1.26.0" }),
    cell("Last Seen", { value: "Now" }),
    s.editor !== "off" && s.applying !== "editor" && cell("Open VS Code", { value: "On this worker's work folder", act: "open" }),
  ]);

const asks = {
  editor: "Turn on the editor on linux-02?",
  outside: "Let scripts run outside the sandbox on linux-02?",
  checkout: "Let agents work in this folder on linux-02?",
};

function sheets(s = state) {
  if (s.asking)
    return `<div class="dimmer"></div>${sheet(asks[s.asking.what], s.asking.sub ? `<p class="l2${s.asking.what === "checkout" ? " mono" : ""}">${esc(s.asking.sub)}</p>` : "", [
      button("Continue with Passkey", "confirm", "pri lg"),
      button("Cancel", "cancel", "lg"),
    ])}`;
  if (s.adding)
    return `<div class="dimmer"></div>${sheet(
      "Add Checkout",
      `<label class="f">Folder on linux-02<input class="field-in mono" data-field="path" value="${esc(s.adding.path)}" placeholder="/home/me/src/web"></label>
       ${s.adding.error ? `<p class="bad">${esc(s.adding.error)}</p>` : ""}`,
      [button("Add", "check", "pri lg"), button("Cancel", "cancel", "lg")],
    )}`;
  return "";
}

export const wide = () => `<div class="win"><div class="mdet-grid">
  <div class="gcol">
    <div class="screenbox"><span class="l3">Idle</span></div>
    ${grp("Hardware", [cell("Processor", { value: "AMD EPYC 7763 · 8 cores" }), cell("Memory", { value: "42% of 32 GB" })])}
    ${system()}
  </div>
  <div class="gcol">${access()}${settingsGroup()}${checkoutsGroup()}${scripts()}${button("Remove…", "", "dest start")}</div>
</div>${sheets()}</div>`;

export const narrow = () => phone("linux-02", `${access()}${settingsGroup()}${checkoutsGroup()}${scripts()}`, sheets());
