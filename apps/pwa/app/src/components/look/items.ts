import type { CSSProperties } from "react";
import { itemUrl } from "../glass/pictures.ts";

const places: Record<string, readonly [zoom: number, x: number, y: number]> = {
  mug: [1.3, 0.581, 0.678],
  laptop: [1.02, 0.501, 0.631],
  books: [1.16, 0.487, 0.718],
  plant: [0.98, 0.495, 0.47],
  bulb: [1.22, 0.5, 0.438],
  pencil: [1.24, 0.523, 0.456],
  brush: [1.24, 0.501, 0.474],
  wrench: [1.16, 0.482, 0.48],
  magnifier: [1.04, 0.431, 0.452],
  camera: [1.12, 0.499, 0.625],
  gamepad: [1.02, 0.523, 0.679],
  duck: [1.16, 0.491, 0.589],
  gift: [1.12, 0.504, 0.592],
  balloon: [1.02, 0.5, 0.491],
};

export function itemStyle(item: string): CSSProperties {
  const [zoom, x, y] = places[item] ?? [1.1, 0.5, 0.5];
  const at = (c: number) => `${(((0.5 - c * zoom) / (1 - zoom)) * 100).toFixed(1)}%`;
  const src = (theme: "dark" | "light") => `url("${itemUrl({ item, theme, small: true })}")`;
  return {
    "--d": src("dark"),
    "--l": src("light"),
    backgroundSize: `${zoom * 100}%`,
    backgroundPosition: `${at(x)} ${at(y)}`,
  } as CSSProperties;
}
