import { type RefObject, useLayoutEffect, useState } from "react";
import { sized } from "../../lib/window/sized.ts";

const GAP = 8;
const REST = 30;

export function fitting(widths: number[], room: number, of = widths.length): number {
  for (let n = widths.length; n > 1; n--) {
    const used = widths.slice(0, n).reduce((sum, w) => sum + w + GAP, -GAP);
    if (used + (of > n ? GAP + REST : 0) <= room) return n;
  }
  return Math.min(1, widths.length);
}

function natural(chip: HTMLElement): number {
  const words = chip.querySelector<HTMLElement>(".one");
  return chip.offsetWidth + (words ? words.scrollWidth - words.clientWidth : 0);
}

export function useFits(box: RefObject<HTMLElement | null>, key: string, of: number): number {
  const [fits, setFits] = useState(Number.POSITIVE_INFINITY);
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    return sized(el, () => {
      if (!el.clientWidth) return;
      const picture = el.querySelector<HTMLElement>(":scope > .pic")?.offsetWidth ?? 0;
      const widths = [...el.querySelectorAll<HTMLElement>(":scope > .bit")].map(natural);
      setFits(fitting(widths, el.clientWidth - (picture && picture + GAP), of));
    });
  }, [box, key, of]);
  return fits;
}
