// Builds the page: a list of screens and the one that is open. #<id> opens a screen.
import { screens } from "./screens.js";
import { esc } from "./ui.js";
import { state } from "./worker.js";

const nav = document.getElementById("nav");
const main = document.getElementById("main");
let group = "";
let list = "<h1>Worker settings</h1>";
for (const s of screens) {
  if (s.group !== group) list += `<h2>${esc(s.group)}</h2>`;
  group = s.group;
  list += `<a href="#${s.id}" data-s="${s.id}">${esc(s.name)}</a>`;
}
nav.innerHTML = `${list}<button type="button" id="theme">Light and dark</button>`;

const current = () => screens.find((s) => s.id === location.hash.slice(1)) ?? screens[0];
function draw() {
  const s = current();
  for (const a of nav.querySelectorAll("a")) a.classList.toggle("on", a.dataset.s === s.id);
  main.innerHTML = `<h2>${esc(s.name)}</h2><p class="why">${esc(s.why)}</p><div class="frames">${s.html()}</div>`;
}

const later = (what, change) => {
  Object.assign(state, { applying: what, asking: null });
  change();
  draw();
  setTimeout(() => {
    state.applying = "";
    draw();
  }, 900);
};

// What a passkey is asked for: turning on what reaches the computer itself. Off never asks.
const ask = (what, change, sub = "") => {
  Object.assign(state, { asking: { what, change, sub }, adding: null });
};

const acts = {
  desktops: () => later("desktops", () => (state.desktops = !state.desktops)),
  outside: () => (state.outside ? (state.outside = false) : ask("outside", () => (state.outside = true))),
  add: () => (state.adding = { path: "", error: "" }),
  cancel: () => Object.assign(state, { asking: null, adding: null }),
  confirm: () => later(state.asking.what, state.asking.change),
  check: () => {
    const path = main.querySelector("[data-field=path]").value.trim();
    if (!path.startsWith("/")) return (state.adding = { path, error: "Give the whole path, from /" });
    if (path.split("/").filter(Boolean).length < 3) return (state.adding = { path, error: "No git repository there" });
    const repo = `acme/${path.split("/").filter(Boolean).pop()}`;
    ask("checkout", () => state.checkouts.push({ repo, path }), path);
  },
};

main.addEventListener("click", (e) => {
  const act = e.target.closest("[data-act]")?.dataset.act;
  if (!act) return;
  if (act.startsWith("drop:")) state.checkouts.splice(Number(act.slice(5)), 1);
  else if (acts[act]) acts[act]();
  else return;
  if (act !== "confirm" && act !== "desktops") draw();
});
main.addEventListener("change", (e) => {
  const key = e.target.dataset.set;
  // A typed field keeps its own words: drawing here would take the button away under the click that left it.
  if (!key) return;
  const value = e.target.value;
  if (key === "idle") state.idle = value;
  // VS Code's own server has a license only the person can accept: Continue does.
  if (key === "editor") {
    const license = value === "code" ? "You accept Microsoft's license for the VS Code server." : "";
    if (value !== "off") ask("editor", () => (state.editor = value), license);
    else later("editor", () => (state.editor = value));
  }
  draw();
});
document.getElementById("theme").addEventListener("click", () => {
  const html = document.documentElement;
  html.dataset.theme = html.dataset.theme === "light" ? "dark" : "light";
});
window.addEventListener("hashchange", () => {
  Object.assign(state, { asking: null, adding: null });
  draw();
  scrollTo(0, 0);
});
draw();
