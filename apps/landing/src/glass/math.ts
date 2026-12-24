export const TAU = Math.PI * 2;
export const mix = (a: number, b: number, k: number) => a + (b - a) * k;
export const clamp = (v: number, low: number, high: number) => Math.max(low, Math.min(high, v));
export const wave = (t: number, perSecond: number, phase = 0) => Math.sin(TAU * (t * perSecond + phase));

export function held<T>(t: number, every: number, steps: readonly (readonly [number, T])[]): T {
  const at = ((t % every) + every) % every;
  let now = (steps[0] as readonly [number, T])[1];
  for (const [from, value] of steps) if (at >= from) now = value;
  return now;
}

export function pulse(t: number, every: number, at: number, half: number): number {
  const off = Math.abs(((((t - at) % every) + every) % every) - half);
  return off < half ? 1 - off / half : 0;
}

export function blinks(t: number, every: number, at: readonly number[], half = 0.085): number {
  return 1 - Math.max(...at.map((a) => pulse(t, every, a, half))) ** 0.7 * 0.95;
}
