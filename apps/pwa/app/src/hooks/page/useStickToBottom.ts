import { useEffect, useLayoutEffect, useRef } from "react";

const HOLDS = 600;
const ROOM = 70;

export function unfolding(from: Element) {
  from.dispatchEvent(new CustomEvent("unfolds", { bubbles: true }));
}

export function useStickToBottom(dep: unknown) {
  const ref = useRef<HTMLDivElement>(null);
  const atBottom = useRef(true);
  const pressed = useRef<{ line: Element; until: number } | null>(null);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const scrolled = () => {
      atBottom.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
    };
    const unfolds = (e: Event) => {
      if (e.target instanceof Element && atBottom.current)
        pressed.current = { line: e.target, until: performance.now() + HOLDS };
    };
    const follow = () => {
      const p = pressed.current;
      if (p && performance.now() < p.until && p.line.isConnected) {
        const box = el.getBoundingClientRect();
        const zoom = box.height / el.offsetHeight || 1;
        const line = el.scrollTop + (p.line.getBoundingClientRect().top - box.top) / zoom;
        el.scrollTop = Math.min(el.scrollHeight - el.clientHeight, line - ROOM);
      } else if (atBottom.current) el.scrollTop = el.scrollHeight;
    };
    el.addEventListener("scroll", scrolled, { passive: true });
    el.addEventListener("unfolds", unfolds);
    const sized = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(follow);
    sized?.observe(el);
    if (el.firstElementChild) sized?.observe(el.firstElementChild, { box: "border-box" });
    return () => {
      el.removeEventListener("scroll", scrolled);
      el.removeEventListener("unfolds", unfolds);
      sized?.disconnect();
    };
  }, []);
  useLayoutEffect(() => {
    const el = ref.current;
    if (el && atBottom.current) el.scrollTop = el.scrollHeight;
  }, [dep]);
  return ref;
}
