/** A small seeded generator (mulberry32), so the graph has the same layout on every visit. */
export function seededRandom(seed: number): () => number {
  let s = seed;
  return () => {
    s |= 0;
    s = (s + 0x6d2b79f5) | 0;
    let t = Math.imul(s ^ (s >>> 15), 1 | s);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

export function clamp01(v: number): number {
  return v < 0 ? 0 : v > 1 ? 1 : v;
}

/** Ease out with a small overshoot: how a node pops in. */
export function easeOutBack(x: number): number {
  const c = 1.70158;
  const v = clamp01(x);
  return 1 + (c + 1) * (v - 1) ** 3 + c * (v - 1) ** 2;
}

export function easeOutCubic(x: number): number {
  return 1 - (1 - clamp01(x)) ** 3;
}

export function easeInOutCubic(x: number): number {
  return x < 0.5 ? 4 * x * x * x : 1 - (-2 * x + 2) ** 3 / 2;
}
