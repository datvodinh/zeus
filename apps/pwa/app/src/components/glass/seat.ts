import { HEAD_LOW, HEAD_WIDE } from "./places.gen.ts";

export interface Seat {
  pixels: number;
  wide: number;
  width: string;
  left: string;
  top: string;
}

export function seatIn(room: number, zoom: number, density: number, large: boolean, hand: boolean): Seat {
  const dots = Math.min(3, density || 1);
  const grid = dots * zoom;
  let pixels = Math.max(2, Math.round((((large ? 0.7 : 0.83) * room) / HEAD_WIDE) * grid));
  if ((pixels - Math.round(room * grid)) % 2) pixels += 1;
  const width = pixels / grid;
  const beside = hand ? Math.round(pixels * 0.05) / grid : 0;
  const top = Math.round(((large ? 0.939 : 0.975) * room - HEAD_LOW * width) * grid) / grid;
  const share = (v: number) => `${(v / room) * 100}%`;
  return {
    pixels,
    wide: pixels / dots,
    width: share(width),
    left: share((room - width) / 2 + beside),
    top: share(top),
  };
}
