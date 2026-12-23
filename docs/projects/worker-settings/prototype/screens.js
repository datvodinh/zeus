// Every screen of the prototype: the page to try, its states, and the options three questions chose from.
import { button, cell, chev, command, dots, frame, grp, pick, sheet, toggle } from "./ui.js";
import { checkoutsGroup, editors, narrow, settingsGroup, wide } from "./worker.js";

const still = { editor: "code-server", desktops: true, idle: "10", checkouts: [{ repo: "acme/web", path: "/home/me/src/web" }], applying: "" };
const card = (label, html) => frame(label, `<div class="win small">${html}</div>`);
const desktops = cell("Agent Desktops", { end: toggle("Agent Desktops", true) });
const idle = cell("Close Idle Sessions", { value: "After 10 min" });
const install = "curl -fsSL https://code-server.dev/install.sh | sh";

const states = () =>
  [
    card("Nothing installed for it", grp("Settings", [cell("Editor", { value: "Not installed", act: "none" }), cell("Agent Desktops", { value: "Not installed", act: "none" }), idle])),
    card("Tapping Not installed", sheet("Install an editor on linux-02", command(install), [button("Done", "", "pri lg")])),
    card("Set by a flag on the computer", grp("Settings", [cell("Editor", { sub: "Set on this computer", value: "code-server" }), desktops, idle])),
    card("The computer takes no settings from here", grp("Settings", [cell("Editor", { value: "Off" }), cell("Agent Desktops", { value: "On" }), idle, cell("Locked on this computer")])),
    card("Being applied", grp("Settings", [cell("Editor", { end: dots }), desktops, idle])),
    card("Changed while the worker is offline", grp("Settings", [cell("Editor", { sub: "When it is back online", end: pick("Editor", "code-server", editors) }), desktops, idle])),
    card("It did not start", grp("Settings", [cell("Editor", { sub: "code-server did not start", bad: true, end: pick("Editor", "code-server", editors) }), desktops, idle])),
    card("The server has no address for editors (D14)", grp("Settings", [cell("Editor", { value: "Not set up on the server", act: "none" }), desktops, idle])),
    card("Remote Desktop, once its viewer ships (D16)", grp("Settings", [cell("Editor", { value: "Off" }), desktops, cell("Remote Desktop", { end: toggle("Remote Desktop", false) }), idle])),
    card("Remote Desktop with no helper", grp("Settings", [cell("Remote Desktop", { value: "Not installed" })]) + grp("Settings, on Linux", [cell("Remote Desktop", { value: "Not available on Linux" })])),
    card("A daemon too old for settings", grp("Settings", [cell("After its next update", { value: "1.24.9" })])),
  ].join("");

const typed = () =>
  card("A. Only what the computer has", grp("Settings", [cell("Editor", { end: pick("Editor", "code-server", editors) }), desktops, idle])) +
  card(
    "B. Also a command you type",
    grp("Settings", [cell("Editor", { end: pick("Editor", "other", [...editors, ["other", "Other…"]]) }), desktops, idle]) +
      sheet("Editor command", '<input class="field-in mono" aria-label="Command" value="/opt/code/bin/code serve-web">', [
        button("Continue with Passkey", "", "pri lg"),
        button("Cancel", "", "lg"),
      ]),
  );

const where = () =>
  card("A. A Settings group on the page", settingsGroup(still) + checkoutsGroup(still)) +
  card(
    "B. Each beside what it is about",
    grp("System", [cell("Daemon", { value: "1.26.0" }), cell("Editor", { end: pick("Editor", "code-server", editors) }), cell("Open VS Code", { end: chev })]) +
      grp("Screen", [desktops]) +
      grp("Access", [cell("Runs Threads", { end: toggle("Runs Threads", true) }), idle]),
  ) +
  card("C. A page of its own", grp("", [cell("Settings", { end: chev, act: "none" })]) + grp("Access", [cell("Runs Threads", { end: toggle("Runs Threads", true) })]));

const adding = () =>
  card(
    "A. On the worker's page only",
    sheet("linux-02 is ready", "", [button("Open linux-02", "", "pri lg"), button("Done", "", "lg")]),
  ) +
  card(
    "B. Also when you add a worker",
    sheet("linux-02 is ready", settingsGroup({ ...still, editor: "off" }), [button("Done", "", "pri lg")]),
  );

export const screens = [
  { id: "page", group: "Try it", name: "The worker's page", why: "Turn the editor on, add a checkout, let scripts out of the sandbox. New here: Settings, Checkouts, and the passkey on Run Outside the Sandbox.", html: () => frame("Web, wide", wide(), "full") },
  { id: "phone", group: "Try it", name: "On the iPhone", why: "The same rows in Details. It shares its state with the wide page.", html: () => frame("iPhone, and the web under 700 px", narrow()) },
  { id: "states", group: "States", name: "When it is not that simple", why: "What each row says when something is missing, set elsewhere, on its way or broken.", html: states },
  { id: "choice-d1", group: "Decided: A", name: "D1: what the app may set", why: "A was chosen. B lets this page run any command on the worker.", html: typed },
  { id: "choice-d10", group: "Decided: A", name: "D10: where the rows go", why: "A was chosen.", html: where },
  { id: "choice-d12", group: "Decided: A", name: "D12: while adding a worker", why: "A was chosen: it is the smaller first version.", html: adding },
];
