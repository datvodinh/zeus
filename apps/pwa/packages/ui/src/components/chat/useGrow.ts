import { type RefObject, useLayoutEffect } from "react";

export function useGrow(ref: RefObject<HTMLTextAreaElement | null>, words: string) {
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el || typeof CSS === "undefined" || CSS.supports("field-sizing", "content")) return;
    el.style.height = "auto";
    el.style.height = `${el.scrollHeight}px`;
  }, [ref, words]);
}
