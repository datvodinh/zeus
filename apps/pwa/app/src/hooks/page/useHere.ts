import { type RefObject, useLayoutEffect } from "react";

/** Marks a page once it stands: what its children draw before that comes with it, what comes later fades in. */
export function useHere(el: RefObject<HTMLElement | null>) {
  useLayoutEffect(() => el.current?.setAttribute("data-here", ""), [el]);
}

/** The page around it stands already: what is drawn now comes late. */
export const stood = (el: Element): boolean => !!el.closest(".page, .tabbody")?.hasAttribute("data-here");
