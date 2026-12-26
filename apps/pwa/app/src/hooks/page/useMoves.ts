import { type RefObject, useLayoutEffect, useRef } from "react";
import { fades, plays, settles } from "../../lib/window/motion.ts";

export function useMoves(list: RefObject<HTMLElement | null>) {
  const was = useRef<Map<string, number> | null>(null);
  useLayoutEffect(() => {
    const el = list.current;
    if (!el) return;
    const before = was.current;
    const now = new Map<string, number>();
    for (const row of el.querySelectorAll<HTMLElement>("[data-moves]")) {
      const id = row.dataset.moves ?? "";
      const at = row.offsetTop;
      now.set(id, at);
      if (!before || !plays()) continue;
      const from = before.get(id);
      if (from === undefined) row.animate([{ opacity: 0 }, { opacity: 1 }], fades());
      else if (from !== at)
        row.animate([{ transform: `translateY(${from - at}px)` }, { transform: "none" }], {
          ...settles(),
          composite: "add",
        });
    }
    was.current = now;
  });
}
