import { type RefObject, useEffect, useState } from "react";

export function isAway(el: { scrollHeight: number; scrollTop: number; clientHeight: number }): boolean {
  return el.scrollHeight - el.scrollTop - el.clientHeight > el.clientHeight * 0.6;
}

export function useScrollDown(ref: RefObject<HTMLElement | null>, count = 0) {
  const [away, setAway] = useState(false);
  const [seen, setSeen] = useState(count);
  if (!away && seen !== count) setSeen(count);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const f = () => setAway(isAway(el));
    el.addEventListener("scroll", f, { passive: true });
    return () => el.removeEventListener("scroll", f);
  }, [ref]);
  const down = () => {
    const el = ref.current;
    if (!el) return;
    const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
    const snap = () => {
      el.scrollTop = el.scrollHeight;
      setAway(false);
    };
    if (still) return snap();
    el.scrollTo({ top: el.scrollHeight, behavior: "smooth" });
    let done = false;
    const end = () => {
      if (done) return;
      done = true;
      el.removeEventListener("scrollend", end);
      snap();
    };
    el.addEventListener("scrollend", end);
    setTimeout(end, 450);
  };
  return { away, fresh: away && count > seen, down };
}
