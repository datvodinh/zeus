/** The sidebar's width (design system 03, The sidebar): 240 until you drag its edge, between 200 and 320. */
export const SIDE = { base: 240, min: 200, max: 320 };

export const clampSide = (width: number): number => Math.round(Math.min(Math.max(width, SIDE.min), SIDE.max));

export function sideWidth(): number {
  const n = Number(localStorage.getItem("sideWidth"));
  return n > 0 ? clampSide(n) : SIDE.base;
}

export function setSideWidth(width: number) {
  localStorage.setItem("sideWidth", String(clampSide(width)));
}

/** Whether you hid the sidebar: kept, as its width is, for the next time the window opens. */
export const sideHidden = (): boolean => localStorage.getItem("sideHidden") === "1";

export function setSideHidden(hidden: boolean) {
  localStorage.setItem("sideHidden", hidden ? "1" : "0");
}
