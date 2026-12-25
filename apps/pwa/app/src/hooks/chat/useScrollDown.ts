import { type RefObject, useEffect, useState } from "react";
import { glide } from "../../lib/window/glide.ts";
import { still } from "../../lib/window/motion.ts";

const SCREENS = 3;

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
    if (still()) el.scrollTop = el.scrollHeight;
    else glide(el, 0.46, SCREENS * el.clientHeight);
  };
  return { away, fresh: away && count > seen, down };
}
