import { rootZoom } from "./textSize.ts";

const LEAST = 120;

const at = (v: number) => `${Math.max(0, Math.round(v / rootZoom()))}px`;

export const keysHigh = (): string => document.documentElement.style.getPropertyValue("--keys");

export function startKeyboard() {
  const vv = window.visualViewport;
  if (!vv) return;
  const root = document.documentElement;
  const fit = () => {
    const hidden = window.innerHeight - vv.height;
    const open = vv.scale < 1.05 && hidden > LEAST;
    if (!open && !root.hasAttribute("data-keys")) return;
    root.toggleAttribute("data-keys", open);
    root.style.setProperty("--keys", open ? at(hidden - vv.offsetTop) : "0px");
    root.style.setProperty("--shift", open ? at(vv.offsetTop) : "0px");
  };
  vv.addEventListener("resize", fit);
  vv.addEventListener("scroll", fit);
}
