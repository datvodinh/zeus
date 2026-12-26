import { asGhost } from "@app/ui";
import { type RefObject, useLayoutEffect } from "react";
import { plays } from "../../lib/window/motion.ts";

const GONE = 260;

/** A tab's page that was left stays for its way out, under the one that comes, where it was scrolled to. */
export function useLeaves(ref: RefObject<HTMLElement | null>) {
  useLayoutEffect(() => {
    const el = ref.current;
    return () => {
      const room = el?.parentElement;
      if (!el || !room || !plays()) return;
      const [left, width] = [el.offsetLeft, el.offsetWidth];
      const [top, bottom] = [el.offsetTop - room.scrollTop, el.offsetTop - room.scrollTop + el.offsetHeight];
      queueMicrotask(() => {
        const next = room.querySelector<HTMLElement>(":scope > .tabbody:not(.left)");
        if (el.isConnected || !next) return;
        const height = Math.min(bottom, room.clientHeight) - top;
        if (height <= 0) return;
        asGhost(el);
        el.classList.add("left");
        const place = { top: top + room.scrollTop, left, width, height };
        for (const [name, at] of Object.entries(place)) el.style.setProperty(name, `${at}px`);
        el.style.setProperty("--turn", getComputedStyle(next).getPropertyValue("--turn"));
        next.before(el);
        setTimeout(() => el.remove(), GONE);
      });
    };
  }, [ref]);
}
