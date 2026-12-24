export interface Beating {
  readonly alive: boolean;
  beat(seconds: number): void;
}

const all = new Set<Beating>();
let asked = 0;
let last = 0;
const calmQuery = typeof matchMedia === "function" ? matchMedia("(prefers-reduced-motion: reduce)") : null;

export const calm = () => calmQuery?.matches === true;

function tick(now: number) {
  asked = 0;
  const seconds = Math.min(0.05, (now - last) / 1000 || 0.016);
  last = now;
  let more = false;
  for (const one of all) {
    if (!one.alive || document.hidden) continue;
    one.beat(seconds);
    more = more || one.alive;
  }
  if (more && !calm()) wake();
}

export function wake() {
  if (!asked && typeof requestAnimationFrame === "function") asked = requestAnimationFrame(tick);
}

export function join(one: Beating): () => void {
  if (all.size === 0) {
    document.addEventListener("visibilitychange", wake);
    calmQuery?.addEventListener("change", wake);
  }
  all.add(one);
  wake();
  return () => {
    all.delete(one);
    if (all.size > 0) return;
    document.removeEventListener("visibilitychange", wake);
    calmQuery?.removeEventListener("change", wake);
  };
}

let pointer: { x: number; y: number; at: number } | null = null;
export const lastPointer = () => (pointer && performance.now() - pointer.at < 2500 ? pointer : null);
if (typeof addEventListener === "function")
  addEventListener("pointermove", (e) => (pointer = { x: e.clientX, y: e.clientY, at: performance.now() }), {
    passive: true,
  });
