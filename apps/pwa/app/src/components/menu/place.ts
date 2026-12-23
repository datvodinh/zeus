import type { MenuSpec } from "./menu.ts";

export interface Spot {
  left: number;
  top: number;
}

export interface Size {
  w: number;
  h: number;
}

export const EDGE = 12;
export const GAP = 12;
const UNDER = 6;

const clamp = (v: number, lo: number, hi: number) => Math.max(lo, Math.min(v, hi));
const atRight = (a: DOMRect, vw: number) => a.left + a.width / 2 > vw / 2;

export function place(m: MenuSpec, w: number, h: number, vw: number, vh: number, phone = false): Spot {
  const a = m.anchor;
  const side = clamp(atRight(a, vw) ? a.right - w : a.left, EDGE, vw - w - EDGE);
  const inside = (top: number) => clamp(top, EDGE, Math.max(EDGE, vh - h - EDGE));
  if (m.from && phone) return { left: side, top: inside(a.top < vh / 2 ? a.top : a.bottom - h) };
  if (m.from) {
    const below = a.bottom + UNDER;
    return { left: side, top: inside(below + h + EDGE <= vh ? below : a.top - UNDER - h) };
  }
  if (!m.touch) {
    const left = m.x + w + EDGE > vw ? m.x - w : m.x;
    const top = m.y + h + EDGE > vh ? m.y - h : m.y;
    return { left: clamp(left, EDGE, vw - w - EDGE), top: inside(top) };
  }
  if (a.bottom + GAP + h + EDGE <= vh) return { left: side, top: a.bottom + GAP };
  if (a.top - GAP - h >= EDGE) return { left: side, top: a.top - GAP - h };
  return { left: side, top: Math.max(EDGE, vh - h - EDGE) };
}

export function placeReactions(m: MenuSpec, menu: Spot, size: Size, vw: number): Spot {
  const a = m.anchor;
  const left = clamp(atRight(a, vw) ? a.right - size.w : a.left, EDGE, vw - size.w - EDGE);
  const over = menu.top < a.top ? menu.top : a.top;
  return { left, top: Math.max(EDGE, over - GAP - size.h) };
}

export function unzoom(m: MenuSpec, z: number): MenuSpec {
  if (z === 1) return m;
  const a = m.anchor;
  const anchor = {
    left: a.left / z,
    top: a.top / z,
    right: a.right / z,
    bottom: a.bottom / z,
    width: a.width / z,
    height: a.height / z,
  };
  return { ...m, x: m.x / z, y: m.y / z, anchor: anchor as DOMRect };
}
