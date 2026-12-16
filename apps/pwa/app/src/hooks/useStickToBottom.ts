import { useEffect, useLayoutEffect, useRef } from "react";

export function useStickToBottom(dep: unknown) {
  const ref = useRef<HTMLDivElement>(null);
  const atBottom = useRef(true);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const f = () => {
      atBottom.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
    };
    el.addEventListener("scroll", f, { passive: true });
    // A feed at its end stays there as its column changes width (the pane sliding in beside it).
    const sized =
      typeof ResizeObserver === "undefined"
        ? undefined
        : new ResizeObserver(() => {
            if (atBottom.current) el.scrollTop = el.scrollHeight;
          });
    sized?.observe(el);
    return () => {
      el.removeEventListener("scroll", f);
      sized?.disconnect();
    };
  }, []);
  useLayoutEffect(() => {
    const el = ref.current;
    if (el && atBottom.current) el.scrollTop = el.scrollHeight;
  }, [dep]);
  return ref;
}
