/** What the popover is placed against, in window coordinates. */
export interface PlaceIn {
  line: { top: number; bottom: number; left: number; textW: number };
  /** The popover's height when nothing limits it. */
  natural: number;
  width: number;
  win: { w: number; h: number };
  /** The composer's top and the feed's top: it stays between them. */
  floor: number;
  ceil: number;
  /** The sidebar's right edge, or 0. */
  minLeft: number;
}

export interface Placed {
  top: number;
  left: number;
  width: number;
  height: number;
  up: boolean;
  arrow: number;
}

const gap = 10;
const edge = 14;

/** Where a group's popover sits: under its line, or over it when the line is low, with its arrow on the words. */
export function place(i: PlaceIn): Placed {
  const width = Math.min(i.width, i.win.w - 2 * edge);
  const below = i.floor - gap - i.line.bottom - gap;
  const above = i.line.top - gap - i.ceil - gap;
  const up = !(below >= Math.min(i.natural, 340) || below >= above);
  const height = Math.round(Math.max(150, Math.min(i.natural, up ? above : below)));
  const top = up ? i.line.top - gap - height : i.line.bottom + gap;
  const anchor = i.line.left + Math.min(i.line.textW / 2, 120);
  const left = Math.round(Math.max(i.minLeft + edge, Math.min(anchor - 70, i.win.w - width - edge)));
  const arrow = Math.round(Math.max(18, Math.min(anchor - left - 11, width - 40)));
  return { top: Math.round(top), left, width, height, up, arrow };
}
