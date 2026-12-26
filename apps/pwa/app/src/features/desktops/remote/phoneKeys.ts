import type { RemoteControls } from "@app/client";
import type { Input } from "../control.ts";

const codes: Record<string, string> = {
  esc: "Escape",
  tab: "Tab",
  enter: "Enter",
  backspace: "Backspace",
  up: "ArrowUp",
  down: "ArrowDown",
  left: "ArrowLeft",
  right: "ArrowRight",
};

const mods: Record<string, string> = {
  ctrl: "ControlLeft",
  option: "AltLeft",
  cmd: "MetaLeft",
  shift: "ShiftLeft",
};

/** The key a character is on, for a shortcut such as ⌘C; undefined where that depends on the keyboard's layout. */
function codeOf(ch: string): string | undefined {
  if (/^[a-z]$/i.test(ch)) return `Key${ch.toUpperCase()}`;
  return /^\d$/.test(ch) ? `Digit${ch}` : undefined;
}

/** Presses and lets go of the modifiers the key bar holds, so one stays down on the computer across what follows. */
export function changeMods(c: RemoteControls, before: Set<string>, now: Set<string>): void {
  for (const m of now) if (!before.has(m)) c.keyDown(mods[m] ?? "");
  for (const m of before) if (!now.has(m)) c.keyUp(mods[m] ?? "");
}

/** Sends what the key bar gives; true when it was a key, which a modifier held for one key lets go after. */
export function sendKeys(c: RemoteControls, e: Input, held: boolean): boolean {
  const text = e.text ?? "";
  const code = e.action === "key" ? codes[text] : e.action === "type" && held ? codeOf(text) : undefined;
  if (code) {
    c.keyDown(code);
    c.keyUp(code);
    return true;
  }
  c.text(text);
  return e.action === "type";
}
