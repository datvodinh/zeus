export interface Input {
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

export interface Point {
  x: number;
  y: number;
}

export const modOrder = ["ctrl", "option", "cmd", "shift"] as const;

export function withMods(e: Input, mods: Set<string>): { e: Input; spends: boolean } {
  const on = modOrder.filter((m) => mods.has(m));
  let out = e;
  if (on.length && e.action === "type" && Array.from(e.text ?? "").length === 1)
    out = { ...out, action: "key" };
  const spends = out.action === "key" || out.action === "click" || out.action === "drag";
  if (spends && on.length) out = { ...out, mods: on };
  return { e: out, spends };
}

const FASTER = 1.6;

export function moveBy(
  at: Point,
  d: Point,
  padWidth: number,
  size: { width: number; height: number },
): Point {
  const speed = FASTER / Math.max(padWidth / size.width, 0.01);
  return {
    x: Math.round(Math.min(Math.max(0, at.x + d.x * speed), size.width)),
    y: Math.round(Math.min(Math.max(0, at.y + d.y * speed), size.height)),
  };
}
