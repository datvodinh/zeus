import { useCallback, useEffect, useLayoutEffect, useRef } from "react";
import { endOf, gliding, stopGlide, stops } from "../../lib/window/glide.ts";
import { Rows, watchRows } from "../../lib/window/rows.ts";
import { sized } from "../../lib/window/sized.ts";

const HOLDS = 600;
const ROOM = 70;
const RESTS = 400;
const NEAR = 80;

export function unfolding(from: Element) {
  from.dispatchEvent(new CustomEvent("unfolds", { bubbles: true }));
}

/** Puts a page as far down as it was, and tells a conversation that it is not at its end. */
export function scrollBack(box: HTMLElement, top: number) {
  box.scrollTop = top;
  box.dispatchEvent(new CustomEvent("scrolledback"));
}

export function useStickToBottom(dep: unknown, loaded = true) {
  const ref = useRef<HTMLDivElement>(null);
  const atBottom = useRef(true);
  const followed = useRef(-1);
  const opened = useRef(Number.POSITIVE_INFINITY);
  const rows = useRef<Rows>(null);
  const pressed = useRef<{ line: Element; until: number; ends: boolean } | null>(null);
  const follow = useCallback(() => {
    const el = ref.current;
    if (!el) return;
    const column = el.firstElementChild;
    if (column instanceof HTMLElement) rows.current?.breaks(column);
    const p = pressed.current;
    const unfolds = !!p && performance.now() < p.until && p.line.isConnected;
    if (column instanceof HTMLElement && !unfolds && rows.current?.stands(el, column, atBottom.current))
      return;
    if (unfolds && p.ends) {
      stopGlide(el);
      const box = el.getBoundingClientRect();
      const zoom = box.height / el.offsetHeight || 1;
      const line = el.scrollTop + (p.line.getBoundingClientRect().top - box.top) / zoom;
      el.scrollTop = Math.min(endOf(el), line - ROOM);
    } else if (!unfolds && atBottom.current && !gliding(el)) {
      el.scrollTop = el.scrollHeight;
      followed.current = el.scrollTop;
    }
    if (!(column instanceof HTMLElement)) return;
    if (!unfolds && !atBottom.current && !gliding(el)) rows.current?.keeps(el, NEAR);
    const rests = performance.now() - opened.current > RESTS;
    rows.current ??= new Rows();
    rows.current.go(el, column, atBottom.current, rests && !unfolds && !gliding(el));
  }, []);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const column = el.firstElementChild;
    const scrolled = () => {
      if (atBottom.current && el.scrollTop === followed.current) return;
      if (column instanceof HTMLElement && rows.current?.sees(el, column) === false) return;
      if (!gliding(el)) atBottom.current = endOf(el) - el.scrollTop < NEAR;
    };
    const lands = () => rows.current?.lands();
    const unfolds = (e: Event) => {
      if (e.target instanceof Element)
        pressed.current = { line: e.target, until: performance.now() + HOLDS, ends: atBottom.current };
    };
    el.addEventListener("scroll", scrolled, { passive: true });
    el.addEventListener("unfolds", unfolds);
    for (const s of stops) el.addEventListener(s, lands, { passive: true });
    const off = [sized(el, follow), column ? watchRows(column, follow) : undefined];
    return () => {
      stopGlide(el);
      el.removeEventListener("scroll", scrolled);
      el.removeEventListener("unfolds", unfolds);
      for (const s of stops) el.removeEventListener(s, lands);
      for (const stop of off) stop?.();
    };
  }, [follow]);
  useLayoutEffect(() => {
    const el = ref.current;
    const back = () => {
      atBottom.current = false;
    };
    el?.addEventListener("scrolledback", back);
    return () => el?.removeEventListener("scrolledback", back);
  }, []);
  useLayoutEffect(() => {
    if (loaded) opened.current = performance.now();
  }, [loaded]);
  useLayoutEffect(follow, [follow, dep]);
  return ref;
}
