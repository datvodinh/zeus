import { response } from "./motion.ts";

const SLOWEST = 0.05;
export const stops = ["wheel", "touchstart", "pointerdown"] as const;
const running = new WeakMap<HTMLElement, () => void>();

export const gliding = (el: HTMLElement): boolean => running.has(el);
export const stopGlide = (el: HTMLElement) => running.get(el)?.();

export const endOf = (el: HTMLElement): number => el.scrollHeight - el.clientHeight;

export function spring(at: number, speed: number, to: number, w: number, dt: number): [number, number] {
  const off = at - to;
  const pull = speed + w * off;
  const left = Math.exp(-w * dt);
  return [to + (off + pull * dt) * left, (speed - w * pull * dt) * left];
}

export function glide(el: HTMLElement, seconds: number, most: number) {
  stopGlide(el);
  const w = (2 * Math.PI) / response(seconds);
  let at = Math.max(el.scrollTop, endOf(el) - most);
  let speed = 0;
  let last = 0;
  let frame = 0;
  const stop = () => {
    cancelAnimationFrame(frame);
    running.delete(el);
    for (const s of stops) el.removeEventListener(s, stop);
  };
  const step = (now: number) => {
    const to = endOf(el);
    [at, speed] = spring(at, speed, to, w, last ? Math.min(SLOWEST, (now - last) / 1000) : 0);
    last = now;
    const lands = Math.abs(to - at) < 0.5 && Math.abs(speed) < 20;
    el.scrollTop = lands ? to : at;
    if (lands || !el.isConnected) stop();
    else frame = requestAnimationFrame(step);
  };
  running.set(el, stop);
  for (const s of stops) el.addEventListener(s, stop, { passive: true });
  el.scrollTop = at;
  frame = requestAnimationFrame(step);
}
