import { type RefObject, useEffect, useRef } from "react";

export interface AskKeys {
  choose: (i: number) => void;
  count: number;
  yes?: () => void;
  no?: () => void;
}

function typing(): boolean {
  const el = document.activeElement;
  if (!(el instanceof HTMLElement)) return false;
  if (el.isContentEditable) return true;
  return el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement;
}

export function useAskKeys(box: RefObject<HTMLElement | null>, on: boolean, keys: AskKeys) {
  const now = useRef(keys);
  useEffect(() => {
    now.current = keys;
  });
  useEffect(() => {
    if (!on) return;
    const down = (e: KeyboardEvent) => {
      if (e.defaultPrevented || e.altKey || !box.current || box.current.closest("[inert]")) return;
      const { yes, no, choose, count } = now.current;
      if (document.querySelector('[role="dialog"], [role="menu"]')) return;
      if (e.metaKey || e.ctrlKey) {
        const act = e.key === "Enter" ? yes : e.key === "Backspace" ? no : undefined;
        if (!act || (typing() && !box.current.contains(document.activeElement))) return;
        e.preventDefault();
        act();
        return;
      }
      const i = Number(e.key) - 1;
      if (typing() || !Number.isInteger(i) || i < 0 || i >= count) return;
      e.preventDefault();
      choose(i);
    };
    window.addEventListener("keydown", down);
    return () => window.removeEventListener("keydown", down);
  }, [on, box]);
}
