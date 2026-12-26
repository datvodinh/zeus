import { useLayoutEffect, useRef } from "react";

export function useScrollPlaces(key: string) {
  const ref = useRef<HTMLDivElement>(null);
  const places = useRef(new Map<string, number>());
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    el.scrollTop = places.current.get(key) ?? 0;
    const keep = () => places.current.set(key, el.scrollTop);
    el.addEventListener("scroll", keep, { passive: true });
    return () => el.removeEventListener("scroll", keep);
  }, [key]);
  return ref;
}
