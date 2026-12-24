import { type RefObject, useLayoutEffect } from "react";

const named = ["data-testid", "role", "id"];

export function useLeave(ref: RefObject<HTMLElement | null>, ms = 260) {
  useLayoutEffect(() => {
    const el = ref.current;
    return () => {
      if (!el || typeof el.animate !== "function") return;
      if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
      queueMicrotask(() => {
        if (el.isConnected) return;
        for (const x of [el, ...el.querySelectorAll("*")]) for (const n of named) x.removeAttribute(n);
        el.inert = true;
        el.setAttribute("aria-hidden", "true");
        document.body.append(el);
        el.getBoundingClientRect();
        el.classList.add("leaving");
        setTimeout(() => el.remove(), ms);
      });
    };
  }, [ref, ms]);
}
