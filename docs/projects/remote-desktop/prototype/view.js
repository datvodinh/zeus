// The remote desktop itself on iPhone: watching, controlling, full screen, and when it cannot connect.
import { esc, phone, screen } from "./ui.js";

const top = (extra = "") =>
  `<div class="overbar"><span class="pill">‹ Studio Mac</span><span class="sp"></span>${extra}<span class="pill">🔊</span></div>`;

const watching = (banner) =>
  phone(
    "",
    `${top('<span class="pill"><span class="dot"></span>Live</span>')}
    <div style="flex:1;display:grid;align-content:center">${screen({ flat: true })}</div>
    ${banner}
    <div style="padding:12px 16px 20px"><span class="btn pri wide">Take Control</span></div>`,
    { dark: true },
  );

const agentBanner = `<div class="banner"><b>Claude Code is using this screen</b> for "Fix the login flow". Taking control
  pauses it until you hand back.</div>`;

const cannot = (title, text, action) =>
  phone(
    "",
    `${top()}<div style="flex:1;display:grid;align-content:center">${screen({
      flat: true,
      mid: `<div><b style="color:var(--l1)">${esc(title)}</b><br />${text}</div>`,
    })}</div><div style="padding:12px 16px 20px">${action}</div>`,
    { dark: true },
  );

export const viewScreens = [
  {
    id: "watch",
    group: "iPhone · remote desktop",
    name: "Watching",
    small: "Video and sound",
    why: `<b>New:</b> the remote desktop is video at up to 60 fps with the Mac's sound (D14, D16). The speaker mutes it.
      Take Control asks for Face ID once per control session, as today.`,
    html: watching(""),
  },
  {
    id: "watch-agent",
    group: "iPhone · remote desktop",
    name: "Watching an agent work",
    small: "Mode 4",
    why: "While a mode 4 agent works on the screen, a line says so, and what Take Control does to it (D22).",
    html: watching(agentBanner),
  },
  {
    id: "control",
    group: "iPhone · remote desktop",
    name: "Controlling",
    small: "Held keys",
    why: `The control view as built (ControlScreen), with two changes: the glass bar gains <b>Sound</b>, and a modifier
      holds as a real key-down on the Mac (D12), so ctrl stays pressed across a drag. The trackpad below works as today.`,
    html: phone(
      "",
      `${top('<span class="pill">You control</span>')}${screen({ flat: true })}
      <div class="glass"><span>Full Screen</span><span>Keyboard</span><span class="on">Sound</span><span>More</span></div>
      <div class="pad">Trackpad</div>
      <div class="keys"><span>esc</span><span>tab</span><span class="held">ctrl</span><span>option</span><span>cmd</span><span>←</span><span>→</span><span>Paste</span></div>`,
      { dark: true },
    ),
  },
  {
    id: "control-agent",
    group: "iPhone · remote desktop",
    name: "Controlling while an agent waits",
    small: "Mode 4",
    why: "After you take control, the agent's thread reads \"Waiting for you to hand back\", as today for the real screen.",
    html: phone(
      "",
      `${top('<span class="pill">You control</span>')}${screen({ flat: true })}
      <div class="banner"><b>Claude Code is paused</b> until you hand back. Back hands it back.</div>
      <div class="glass"><span>Full Screen</span><span>Keyboard</span><span class="on">Sound</span><span>More</span></div>
      <div class="pad">Trackpad</div>`,
      { dark: true },
    ),
  },
  {
    id: "full",
    group: "iPhone · remote desktop",
    name: "Full screen",
    small: "Landscape",
    why: "Unchanged from the control view's full screen, with Sound added to the rail.",
    html: phone(
      "",
      `<div style="display:flex;height:100%"><div style="flex:1;display:grid;align-content:center">${screen({
        flat: true,
      })}</div>
      <div style="width:64px;display:flex;flex-direction:column;gap:10px;align-items:center;justify-content:center">
      <span class="pill">⤡</span><span class="pill">✋</span><span class="pill">⌨</span><span class="pill">🔊</span><span class="pill">…</span></div></div>`,
      { land: true, dark: true },
    ),
  },
  {
    id: "cannot",
    group: "iPhone · remote desktop",
    name: "When it cannot connect",
    small: "Four reasons",
    why: `There is no frames fallback for the remote desktop (D9). Each reason the broker or the daemon knows gets its own
      words and its own way out.`,
    html: `<div class="row">${[
      cannot(
        "The server's media ports are closed",
        "Your broker needs its UDP ports open for the remote desktop. Its administrator runs <i>mise run doctor</i>.",
        '<span class="btn wide">Try Again</span>',
      ),
      cannot(
        "Allow it on Studio Mac",
        "Screen Recording or Accessibility is off for Remote Desktop Helper.",
        '<span class="btn wide">How to Allow It</span>',
      ),
      cannot(
        "This Mac can't share its screen",
        "Remote desktop needs a Mac with Apple silicon and macOS 14.2 or later.",
        '<span class="btn wide">Done</span>',
      ),
      cannot(
        "Studio Mac is updating",
        "It takes the new version when it is idle. This page connects when it is back.",
        '<span class="btn wide">Done</span>',
      ),
    ].join("")}</div>`,
  },
];
