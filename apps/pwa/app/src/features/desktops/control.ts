// What you send while you drive a desktop, in its own pixels, and the modifiers the key bar holds for it.

export interface Input {
  /** click | double | move | drag | type | key | paste | scroll */
  action: string;
  x?: number;
  y?: number;
  toX?: number;
  toY?: number;
  text?: string;
  dy?: number;
  button?: string;
  mods?: string[];
}

export const modOrder = ["ctrl", "option", "cmd", "shift"] as const;

const glyphs: Record<string, string> = { ctrl: "⌃", option: "⌥", cmd: "⌘", shift: "⇧" };

/** The held modifiers as the status line shows them, "⌃⌘", in the key bar's order. */
export const modGlyphs = (mods: Set<string>) =>
  modOrder
    .filter((m) => mods.has(m))
    .map((m) => glyphs[m])
    .join("");

/** One input with the modifiers held or locked: a typed character becomes a key, and a key, click or drag carries
 * them. `spends` says whether a modifier held for one input lets go. */
export function withMods(e: Input, mods: Set<string>): { e: Input; spends: boolean } {
  const on = modOrder.filter((m) => mods.has(m));
  let out = e;
  if (on.length && e.action === "type" && Array.from(e.text ?? "").length === 1)
    out = { ...out, action: "key" };
  const spends = out.action === "key" || out.action === "click" || out.action === "drag";
  if (spends && on.length) out = { ...out, mods: on };
  return { e: out, spends };
}

/** Moves the cursor by a drag on the trackpad, faster than the finger, and keeps it on the desktop. */
export function moveBy(
  at: { x: number; y: number },
  d: { x: number; y: number },
  padWidth: number,
  size: { width: number; height: number },
): { x: number; y: number } {
  const speed = 1.6 / Math.max(padWidth / size.width, 0.01);
  return {
    x: Math.round(Math.min(Math.max(0, at.x + d.x * speed), size.width)),
    y: Math.round(Math.min(Math.max(0, at.y + d.y * speed), size.height)),
  };
}
