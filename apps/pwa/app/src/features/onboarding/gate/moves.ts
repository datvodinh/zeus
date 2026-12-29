import { still } from "../../../lib/window/motion.ts";
import { rootZoom } from "../../../lib/window/textSize.ts";

/** How long each part takes, in milliseconds. The iPhone, iPad and Mac app has the same numbers. */
export const times = { check: 800, enter: 780, leave: 640, fade: 380, calm: 180 };

const SETTLES = "cubic-bezier(0.2, 0.9, 0.3, 1)";
const STEPS = 30;
const ARC = 26;

/** Mochi in the account button, where the page that shows has one. */
export const seat = () => document.querySelector<HTMLElement>(".inside .face.seat");

const plays = (el: Element | null): el is HTMLElement => el !== null && typeof el.animate === "function";

/** The app comes out of the depth, or goes back into it. The fade ends before the rest does. */
export function moveApp(inside: HTMLElement | null, back: boolean): () => void {
  if (!plays(inside)) return () => {};
  const away = { transform: "scale(0.955)", filter: "blur(14px)" };
  const here = { transform: "none", filter: "blur(0)" };
  const between = <T>(from: T, to: T) => (back ? [to, from] : [from, to]);
  const fill = "both" as const;
  const calm = still();
  const fades = inside.animate(between({ opacity: 0 }, { opacity: 1 }), {
    duration: calm ? times.calm : back ? 380 : 420,
    delay: calm || back ? 0 : 60,
    easing: "ease",
    fill,
  });
  const moves = calm
    ? undefined
    : inside.animate(between(away, here), {
        duration: back ? 520 : 620,
        easing: back ? "ease" : SETTLES,
        fill,
      });
  return () => {
    fades.cancel();
    moves?.cancel();
  };
}

/** Mochi flies from the middle of the window to its seat on the account button, on a slight arc, or back from it. */
export function fly(mochi: HTMLElement | null, at: HTMLElement | null, back: boolean): () => void {
  if (!plays(mochi) || still()) return () => {};
  const from = mochi.getBoundingClientRect();
  const to = at?.getBoundingClientRect();
  if (!to?.width || !from.width) return () => {};
  const zoom = rootZoom();
  const dx = (to.x + to.width / 2 - (from.x + from.width / 2)) / zoom;
  const dy = (to.y + to.height / 2 - (from.y + from.height / 2)) / zoom;
  const small = to.width / from.width;
  const path = Array.from({ length: STEPS + 1 }, (_, i) => {
    const t = i / STEPS;
    const k = t * t * (3 - 2 * t);
    const y = dy * (k * k * 0.55 + k * 0.45) - Math.sin(Math.PI * t) * ARC;
    return { transform: `translate(${dx * k}px, ${y}px) scale(${1 + (small - 1) * (1 - (1 - k) ** 1.6)})` };
  });
  const flight = mochi.animate(back ? path.toReversed() : path, {
    duration: back ? 640 : 720,
    easing: "linear",
    fill: back ? "backwards" : "both",
  });
  return () => flight.cancel();
}
