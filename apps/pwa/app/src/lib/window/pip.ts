import { store, useStore } from "../store.ts";

export type Corner = "tl" | "tr" | "bl" | "br";

interface Pip {
  thread: string;
  corner: Corner;
}

const pip = store<Pip>({ thread: "", corner: "tr" });

const change = (next: Partial<Pip>) => pip.set({ ...pip.get(), ...next });

export const pipNow = pip.get;

export const usePip = (): Pip => useStore(pip);

/** Floats a thread's screen over the app (the Apple apps' `nav.pip`). */
export const floatPip = (thread: string) => change({ thread });

/** Closes the tile, or only the tile of this thread when one is named. */
export function closePip(thread?: string) {
  if (!thread || pip.get().thread === thread) change({ thread: "" });
}

export const settlePip = (corner: Corner) => change({ corner });

/** The corner nearest where a drag let go, the tile's centre against the window's halves. */
export function nearestCorner(x: number, y: number, width: number, height: number): Corner {
  return `${y < height / 2 ? "t" : "b"}${x < width / 2 ? "l" : "r"}` as Corner;
}

/** Whether leaving a thread's page floats its screen: it was open, there is one, and the thread works. */
export function floatsOnLeave(open: boolean, hasScreen: boolean, state: string | undefined): boolean {
  return open && hasScreen && state === "working";
}
