import { useCallback, useEffect, useLayoutEffect, useRef } from "react";
import { endOf, glide, gliding, stopGlide } from "../../lib/window/glide.ts";
import { keysHigh } from "../../lib/window/keyboard.ts";
import { plays, settles, still } from "../../lib/window/motion.ts";

const HOLDS = 600;
const ROOM = 70;
const RESTS = 400;
const NEAR = 80;
const STEP = 12;
const RIDE = 160;

export function unfolding(from: Element) {
  from.dispatchEvent(new CustomEvent("unfolds", { bubbles: true }));
}

function closes(el: HTMLElement, column: HTMLElement, by: number) {
  if (!plays() || column.getAnimations().length) return;
  const low = Number.parseFloat(getComputedStyle(column).paddingBottom);
  column.animate({ paddingBottom: [`${low + by}px`, `${low}px`] }, settles());
  el.scrollTop = el.scrollHeight;
}

export function useStickToBottom(dep: unknown, loaded = true) {
  const ref = useRef<HTMLDivElement>(null);
  const atBottom = useRef(true);
  const opened = useRef(Number.POSITIVE_INFINITY);
  const high = useRef(0);
  const keys = useRef(keysHigh());
  const pressed = useRef<{ line: Element; until: number } | null>(null);
  const follow = useCallback(() => {
    const el = ref.current;
    if (!el) return;
    const column = el.firstElementChild instanceof HTMLElement ? el.firstElementChild : null;
    const was = high.current;
    high.current = column?.offsetHeight ?? 0;
    const withKeys = keysHigh() !== keys.current;
    keys.current = keysHigh();
    const p = pressed.current;
    if (p && performance.now() < p.until && p.line.isConnected) {
      stopGlide(el);
      const box = el.getBoundingClientRect();
      const zoom = box.height / el.offsetHeight || 1;
      const line = el.scrollTop + (p.line.getBoundingClientRect().top - box.top) / zoom;
      el.scrollTop = Math.min(endOf(el), line - ROOM);
      return;
    }
    if (!atBottom.current || gliding(el)) return;
    const rests = performance.now() - opened.current > RESTS && !still();
    if (rests && endOf(el) - el.scrollTop >= STEP)
      return glide(el, 0.36, withKeys ? Number.POSITIVE_INFINITY : RIDE);
    el.scrollTop = el.scrollHeight;
    if (rests && column && was - high.current >= STEP) closes(el, column, was - high.current);
  }, []);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const scrolled = () => {
      if (!gliding(el)) atBottom.current = endOf(el) - el.scrollTop < NEAR;
    };
    const unfolds = (e: Event) => {
      if (e.target instanceof Element && atBottom.current)
        pressed.current = { line: e.target, until: performance.now() + HOLDS };
    };
    el.addEventListener("scroll", scrolled, { passive: true });
    el.addEventListener("unfolds", unfolds);
    const sized = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(follow);
    sized?.observe(el);
    if (el.firstElementChild) sized?.observe(el.firstElementChild, { box: "border-box" });
    return () => {
      stopGlide(el);
      el.removeEventListener("scroll", scrolled);
      el.removeEventListener("unfolds", unfolds);
      sized?.disconnect();
    };
  }, [follow]);
  useLayoutEffect(() => {
    if (loaded) opened.current = performance.now();
  }, [loaded]);
  useLayoutEffect(follow, [follow, dep]);
  return ref;
}
