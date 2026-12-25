import { type RefObject, useLayoutEffect, useRef } from "react";

/** Marks a page once it stands: what its children draw before that comes with it, what comes later fades in. */
export function useHere<T extends HTMLElement>(at = 0): RefObject<T | null> {
  const el = useRef<T>(null);
  useLayoutEffect(() => el.current?.setAttribute("data-here", ""), [at]);
  return el;
}
