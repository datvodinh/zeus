// Builds the page: one section a screen, a list on the left, the theme switch at its foot. #<id> opens a screen.
import { computerScreens } from "./computer.js";
import { esc } from "./ui.js";
import { viewScreens } from "./view.js";
import { webScreens } from "./web.js";

const screens = [...computerScreens, ...viewScreens, ...webScreens];
const nav = document.getElementById("nav");
const main = document.getElementById("main");

let group = "";
for (const s of screens) {
  if (s.group !== group) {
    group = s.group;
    nav.insertAdjacentHTML("beforeend", `<h2>${esc(group)}</h2>`);
  }
  nav.insertAdjacentHTML("beforeend", `<button data-s="${s.id}">${esc(s.name)}<small>${esc(s.small)}</small></button>`);
  main.insertAdjacentHTML(
    "beforeend",
    `<section id="${s.id}"><h2>${esc(s.name)}</h2><p class="why">${s.why}</p><div class="row">${s.html}</div></section>`,
  );
}
nav.insertAdjacentHTML("beforeend", '<div class="theme"><button id="theme">Light and dark<small>Switch the theme</small></button></div>');

function show(id) {
  const target = screens.some((s) => s.id === id) ? id : screens[0].id;
  for (const el of document.querySelectorAll("section, nav button[data-s]")) {
    el.classList.toggle("on", el.id === target || el.dataset.s === target);
  }
}

nav.addEventListener("click", (e) => {
  const b = e.target.closest("button");
  if (!b) return;
  if (b.id === "theme") {
    const html = document.documentElement;
    html.dataset.theme = html.dataset.theme === "dark" ? "light" : "dark";
    return;
  }
  location.hash = b.dataset.s;
});
window.addEventListener("hashchange", () => show(location.hash.slice(1)));
show(location.hash.slice(1));
