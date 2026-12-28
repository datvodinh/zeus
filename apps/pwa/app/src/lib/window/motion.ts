const WHOLE = 1.6;

const read = (name: string) => getComputedStyle(document.documentElement).getPropertyValue(name).trim();

export const still = (): boolean => matchMedia("(prefers-reduced-motion: reduce)").matches;

export const plays = (): boolean => typeof Element.prototype.animate === "function" && !still();

const pace = (): number => Number.parseFloat(read("--pace")) || 1;

export const response = (seconds: number): number => (seconds * pace()) / WHOLE;

function timing(name: "settle" | "travel", otherwise: number): KeyframeAnimationOptions {
  const curve = read(`--ease-${name}`).replaceAll(/\s+/g, " ");
  const known = curve !== "" && CSS.supports("animation-timing-function", curve);
  const seconds = Number.parseFloat(read(`--native-motion-${name}`)) || otherwise;
  return { duration: seconds * pace() * 1000, easing: known ? curve : "cubic-bezier(0.2, 0.9, 0.3, 1)" };
}

export const settles = (): KeyframeAnimationOptions => timing("settle", 0.36);

/** The movement of a pane that comes or goes. */
export const travels = (): KeyframeAnimationOptions => timing("travel", 0.44);

/** A whole page that leaves, or one that comes in. */
export const pages = (): KeyframeAnimationOptions => ({ ...settles(), duration: 0.46 * WHOLE * 1000 });

export const fades = (): KeyframeAnimationOptions => ({ duration: 160, easing: "ease-out" });
