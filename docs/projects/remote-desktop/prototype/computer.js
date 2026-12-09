// The computer's page on iPhone: the remote desktop gets its own group, apart from the agents' desktops.
import { cell, esc, grp, labelled, phone, screen, status } from "./ui.js";

const M = { name: "Studio Mac", line: "Online · macOS 15.2" };

const rest = (agentsOnScreen) =>
  grp([
    cell("Agent Desktops", { icon: "▦", sub: "2 running · watch only", chev: true }),
    cell("Threads here", { sub: "Fix the login flow · Weekly report", chev: true }),
    cell("Agents", { sub: "Claude Code · Codex", chev: true }),
  ]) +
  grp([cell("Let Agents Use This Screen", { sub: "Computer use on the Mac itself", sw: agentsOnScreen })], {
    head: "Computer use",
    foot: agentsOnScreen
      ? "Agents click and type on this Mac's own screen. When you take control, they wait until you hand back."
      : "Off: agents use their own sandboxed desktops only.",
  }) +
  grp([cell("Details", { sub: "macOS 15.2 · arm64 · 1.42.0", chev: true })]);

const remoteOff = grp([cell("Remote Desktop", { icon: "🖥", sub: "Off", sw: false })], {
  head: "Remote desktop",
  foot: "See, hear and control this Mac from your devices. Turning it on asks for Face ID.",
});

const ready = (tag, line) =>
  `<p class="grp-head">Remote desktop</p>
  <div class="grp" style="padding:10px">${screen({ tag })}
    <div class="cell" style="padding:12px 4px 2px"><span class="t">${esc(line)}<span class="sub">Still from 2 min ago</span></span>
    <span class="btn pri">Open</span></div></div>`;

const remoteOn = grp([cell("Remote Desktop", { icon: "🖥", sw: true })], { foot: "Turning it off ends every view and hands back." });

export const computerScreens = [
  {
    id: "off",
    group: "iPhone · computer page",
    name: "Remote desktop off",
    small: "The first time",
    why: `<b>Changed:</b> the remote desktop is its own group (D4), with one switch, where "Real screen" had two. The agents'
      use of the screen is its own switch under Computer use (mode 4, D3), independent of the remote desktop (D28).
      "Screen" is now <b>Agent Desktops</b>, watch only.`,
    html: phone(M.name, status(M.line) + remoteOff + rest(false)),
  },
  {
    id: "turn-on",
    group: "iPhone · computer page",
    name: "Turning it on",
    small: "Face ID",
    why: "The switch asks for Face ID with the device key, as Show Real Screen does today.",
    html: phone(
      M.name,
      `<div style="display:flex;flex-direction:column;height:100%"><div style="opacity:.35">${status(M.line)}${remoteOff}</div>
      <div class="sheet"><div class="big">🖥</div><h3>Turn on the remote desktop of ${M.name}?</h3>
      <p>You can then see, hear and control this Mac from your signed-in devices.</p>
      <span class="btn pri wide">Continue with Face ID</span><span class="btn wide">Cancel</span></div></div>`,
    ),
  },
  {
    id: "allow",
    group: "iPhone · computer page",
    name: "Waiting for the Mac's permission",
    small: "First time on a Mac",
    why: `A Mac asks its own user before any app may record the screen or control it. The helper (D20) asks once on the
      Mac; the page waits and says what to do there. Linux and Windows skip this state.`,
    html: phone(
      M.name,
      status(M.line) +
        remoteOn +
        `<div class="grp" style="padding:16px"><b>Allow it on ${M.name}</b>
        <ol class="steps" style="margin-top:8px"><li>On the Mac, a window asks to allow <b>Remote Desktop Helper</b>.</li>
        <li>Open System Settings › Privacy &amp; Security and turn it on under <b>Screen &amp; System Audio Recording</b> and <b>Accessibility</b>.</li></ol>
        <p class="note"><span class="dot idle"></span>Waiting for the Mac…</p></div>` +
        rest(false),
    ),
  },
  {
    id: "ready",
    group: "iPhone · computer page",
    name: "Remote desktop ready",
    small: "Nobody watching",
    why: `When on, the group shows a still of the screen, sent every 30 seconds and kept in the broker's memory only
      (D27), and <b>Open</b>. Video starts only when you open it.`,
    html: phone(M.name, status(M.line) + ready("", "Ready") + remoteOn + rest(true)),
  },
  {
    id: "agent-busy",
    group: "iPhone · computer page",
    name: "An agent is using the screen",
    small: "Mode 4",
    why: `An agent doing computer use on the Mac itself (mode 4) shows on the still and in the line. Opening the remote
      desktop watches it work; it does not stop it (D22).`,
    html: phone(
      M.name,
      status(M.line) + ready("Claude Code", "Claude Code is using the screen · Fix the login flow") + remoteOn + rest(true),
    ),
  },
  {
    id: "agent-desktops",
    group: "iPhone · agent desktops",
    name: "Agent desktops",
    small: "Was Screen",
    why: `<b>Changed:</b> the list holds only agents' sandboxes, as JPEG thumbnails (D2). The standing sandbox and the real
      screen tile are gone (D26, D4). Nothing here takes control.`,
    html: phone(
      "Agent Desktops",
      `<div class="tiles">${[
        ["Claude Code", "Fix the login flow", "Working"],
        ["Codex", "Weekly report", "Working"],
      ]
        .map(
          ([a, t, s]) =>
            `<div class="tile">${screen({ tag: a, cursor: false })}<p class="cap">${esc(t)}<small>${esc(s)}</small></p></div>`,
        )
        .join("")}</div><p class="note" style="margin-top:16px">Agents' desktops are sandboxes you watch. To use this Mac yourself, open its Remote Desktop.</p>`,
      { sub: M.name },
    ),
  },
  {
    id: "agent-desktop",
    group: "iPhone · agent desktops",
    name: "One agent desktop",
    small: "Watch only",
    why: `<b>Changed:</b> Control is gone; Open Thread stays. The picture is frames, about 3 a second, with the step the
      agent is on.`,
    html: labelled(
      "",
      phone(
        "Fix the login flow",
        `${screen({ tag: "Claude Code" })}<p class="status" style="margin-top:12px">Step 14 · Filling in the sign-in form</p>
        <span class="btn wide">Open Thread</span>`,
        { sub: "Claude Code · sandbox" },
      ),
    ),
  },
];
