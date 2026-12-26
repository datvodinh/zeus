import { asGhost } from "@app/ui";
import { type RefObject, useLayoutEffect } from "react";
import { fades, plays } from "../../lib/window/motion.ts";

const sizes = ["--dock", "--first"];

/** What leaves a page that stays keeps its place in it until it has faded. */
export function useFades(ref: RefObject<HTMLElement | null>) {
  useLayoutEffect(() => {
    const el = ref.current;
    return () => {
      const room = el?.parentElement;
      if (!el || !room || !plays()) return;
      const page = room.closest<HTMLElement>(".page");
      const stood = sizes.map((name) => [name, page?.style.getPropertyValue(name) ?? ""] as const);
      queueMicrotask(() => {
        if (el.isConnected || !room.isConnected) return;
        asGhost(el);
        for (const [name, at] of stood) el.style.setProperty(name, at);
        room.append(el);
        const fade = el.animate({ opacity: [1, 0] }, { ...fades(), fill: "forwards" });
        fade.addEventListener("finish", () => el.remove());
      });
    };
  }, [ref]);
}
