// One section a screen, a list on the left, the theme switch at its foot. #<id> opens a screen.
const chat = (extra, feed) => `<div class="mac">${extra}<div class="feed">${feed}</div>
  <div class="composer">+ <span>Message</span></div></div>`;

const lines = [
  '<div class="mine">Can you check the checkout tests before the release?</div>',
  '<div class="theirs">The checkout tests pass. Two are slow: the currency one takes 14 s.</div>',
  '<div class="mine">Fix the currency rounding first.</div>',
];

const cell = (t, v = "", chev = false) =>
  `<div class="cell"><span class="t">${t}</span>${v ? `<span class="v">${v}</span>` : ""}${chev ? '<span class="chev">›</span>' : ""}</div>`;

const screens = [
  {
    id: "find",
    name: "Find in chat",
    small: "Command F, Mac and iPad",
    why: "Command F opens the bar at the top of the chat or thread. Return goes to the next match, Shift Return to the previous one, Escape or Done closes it and the chat stays where it is.",
    html: `<div><p class="label">Mac, a chat with two matches</p>${chat(
      `<div class="findbar"><span class="field">currency</span><span class="count">2 of 2</span>
        <span class="circle">↑</span><span class="circle">↓</span><span class="circle">Done</span></div>`,
      `${lines[0]}<div class="theirs">The checkout tests pass. Two are slow: the <mark>currency</mark> one takes 14 s.</div>
       <div class="mine">Fix the <mark class="now">currency</mark> rounding first.</div>`,
    )}</div>`,
  },
  {
    id: "numbers",
    name: "Answer with a number",
    small: "Keys 1 to 9 with a keyboard",
    why: "With a keyboard, each option shows its number at the trailing edge. A number key picks it while the focus is not in a text field; in the composer the key types the digit.",
    html: `<div><p class="label">Mac, a question in the chat</p>${chat(
      "",
      `${lines[0]}</div><div class="question"><p>Which branch should the fix go on?</p>
        ${cell("release/2.4", '<span class="key">1</span>')}${cell("main", '<span class="key">2</span>')}${cell("A new branch", '<span class="key">3</span>')}`,
    )}</div>`,
  },
  {
    id: "drop",
    name: "Drop files on the chat",
    small: "Files in, Mac and iPad",
    why: "While files are dragged over a chat or a thread, the column shows a dashed outline. Dropped, they join the composer as attachments, as the plus's Files does.",
    html: `<div><p class="label">During the drag</p>${chat('<div class="drop">Drop to attach</div>', lines.join(""))}</div>
      <div><p class="label">After the drop</p><div class="mac"><div class="feed">${lines.join("")}</div>
      <div class="composer">+ <span>Message</span><span class="attach"><span>invoice.pdf</span><span>rates.csv</span></span></div></div></div>`,
  },
  {
    id: "found",
    name: "A found message",
    small: "Search and Command F",
    why: "A message opened from search is scrolled to the middle with the selection fill (white at 13%, as a selected sidebar row), fading out over 1.5 s. The same fill marks Command F's current match.",
    html: `<div><p class="label">Mac, just opened from search</p>${chat(
      "",
      `${lines[0]}<div class="theirs found">The checkout tests pass. Two are slow: the currency one takes 14 s.</div>${lines[2]}`,
    )}</div>`,
  },
  {
    id: "settings",
    name: "Mac Settings",
    small: "General and Advanced",
    why: "The Settings window (558 wide) gets the iPhone's last group. General and Advanced push inside the window, with a back button, as on the iPhone.",
    html: `<div><p class="label">Settings</p><div class="mac" style="width:500px;padding:20px">
        <div class="grp">${cell("Dana Reyes", "dana@example.com")}${cell("Backup", "On", true)}</div>
        <div class="grp">${cell("Text Size", "Default", true)}${cell("Appearance", "Dark", true)}</div>
        <div class="grp">${cell("Agents Ask Before", "", true)}${cell("Notifications", "", true)}${cell("Show in menu bar", "On")}</div>
        <div class="grp">${cell("General", "", true)}${cell("Advanced", "", true)}</div></div></div>
      <div><p class="label">General, pushed</p><div class="mac" style="width:500px;padding:20px">
        <div class="nav-row"><span class="side">‹ Settings</span><span>General</span><span class="side"></span></div>
        <div class="grp">${cell("Time Zone", "Europe/Berlin", true)}${cell("Model for New Threads", "Default", true)}</div></div></div>`,
  },
  {
    id: "connection",
    name: "Add and Edit Connection",
    small: "iPhone, iPad and Mac (0.9)",
    why: "The connection as the web and the connectors project define it: what it is for, values as variable and value, and the hosts it is used for, or Agents see the values. Edit keeps a value left empty.",
    html: `<div><p class="label">Add Connection</p><div class="phone">
        <div class="nav-row"><span class="side">Cancel</span><span>Add Connection</span><span class="side">Add</span></div>
        <div class="grp">${cell("Name", "Stripe")}</div>
        <div class="grp-head">What it is for</div><div class="grp">${cell('<span class="v">Payments in the test account</span>')}</div>
        <div class="grp-head">Values</div><div class="grp">${cell('<span class="mono">STRIPE_API_KEY</span>', "••••")}${cell('<span class="v">+ Add a value</span>')}</div>
        <div class="grp-head">Where it is used</div><div class="grp">${cell('<span class="mono">api.stripe.com</span>')}${cell("Agents see the values", "Off")}</div>
        <p class="grp-foot">Agents use the values only with these hosts.</p></div></div>
      <div><p class="label">Edit Connection</p><div class="phone">
        <div class="nav-row"><span class="side">Cancel</span><span>Stripe</span><span class="side">Save</span></div>
        <div class="grp-head">What it is for</div><div class="grp">${cell('<span class="v">Payments in the test account</span>')}</div>
        <div class="grp-head">Values</div><div class="grp">${cell('<span class="mono">STRIPE_API_KEY</span>', "Keep ••••4242")}</div>
        <p class="grp-foot">Leave a value empty to keep the one stored.</p>
        <div class="grp-head">Where it is used</div><div class="grp">${cell('<span class="mono">api.stripe.com</span>')}</div></div></div>`,
  },
  {
    id: "hardware",
    name: "Machine hardware",
    small: "A machine's page",
    why: "After the Signed in group: the processor and graphics, then the load, memory and disk as meters while the machine is online, as plain values when it is not. No group for a daemon too old to say.",
    html: `<div><p class="label">Online</p><div class="phone">
        <div class="nav-row"><span class="side">‹ Machines</span><span>mac-studio</span><span class="side"></span></div>
        <div class="grp-head">Hardware</div><div class="grp">${cell("Processor", "M3 Max · 16 cores")}${cell("Graphics", "Apple M3 Max")}
        <div class="cell"><span class="t">Processor Load<div class="meter"><i style="width:34%"></i></div></span><span class="v">34%</span></div>
        <div class="cell"><span class="t">Memory<div class="meter"><i style="width:61%"></i></div></span><span class="v">61% of 64 GB</span></div>
        <div class="cell"><span class="t">Disk<div class="meter"><i style="width:40%"></i></div></span><span class="v">600 GB free of 1 TB</span></div></div></div></div>
      <div><p class="label">Offline</p><div class="phone">
        <div class="nav-row"><span class="side">‹ Machines</span><span>linux-02</span><span class="side"></span></div>
        <div class="grp-head">Hardware</div><div class="grp">${cell("Processor", "Xeon · 8 cores")}${cell("Memory", "16 GB")}${cell("Disk", "100 GB")}</div></div></div>`,
  },
];

const nav = document.getElementById("nav");
const main = document.getElementById("main");
for (const s of screens) {
  nav.insertAdjacentHTML("beforeend", `<button data-s="${s.id}">${s.name}<small>${s.small}</small></button>`);
  main.insertAdjacentHTML(
    "beforeend",
    `<section id="${s.id}"><h2>${s.name}</h2><p class="why">${s.why}</p><div class="row">${s.html}</div></section>`,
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
