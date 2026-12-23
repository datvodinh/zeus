import { useSyncExternalStore } from "react";

export type Corner = "tl" | "tr" | "bl" | "br";

interface Pip {
  thread: string;
  corner: Corner;
}

let state: Pip = { thread: "", corner: "tr" };
const listeners = new Set<() => void>();

function set(next: Partial<Pip>) {
  state = { ...state, ...next };
  for (const f of listeners) f();
}

/** Floats a thread's screen over the app (the Apple apps' `nav.pip`). */
export function floatPip(thread: string) {
  set({ thread });
}

/** Closes the tile, or only the tile of this thread when one is named. */
export function closePip(thread?: string) {
  if (!state.thread || (thread && state.thread !== thread)) return;
  set({ thread: "" });
}

export function settlePip(corner: Corner) {
  set({ corner });
}

export function pipNow(): Pip {
  return state;
}

export function usePip(): Pip {
  return useSyncExternalStore((f) => {
    listeners.add(f);
    return () => listeners.delete(f);
  }, pipNow);
}

/** The corner nearest where a drag let go, the tile's centre against the window's halves. */
export function nearestCorner(x: number, y: number, width: number, height: number): Corner {
  return `${y < height / 2 ? "t" : "b"}${x < width / 2 ? "l" : "r"}` as Corner;
}

/** Whether leaving a thread's page floats its screen: it was open, there is one, and the thread works. */
export function floatsOnLeave(open: boolean, hasScreen: boolean, state: string | undefined): boolean {
  return open && hasScreen && state === "working";
}
