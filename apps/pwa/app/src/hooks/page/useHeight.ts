import { useLayoutEffect, useRef, useState } from "react";

export function useHeight(part = "") {
  const ref = useRef<HTMLDivElement>(null);
  const [height, setHeight] = useState<number>();
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    const fit = () => setHeight(el.offsetHeight || undefined);
    fit();
    if (typeof ResizeObserver === "undefined") return;
    const sized = new ResizeObserver(fit);
    sized.observe(el);
    return () => sized.disconnect();
  }, [part]);
  return { ref, height };
}
