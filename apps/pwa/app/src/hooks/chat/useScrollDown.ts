import { type RefObject, useEffect, useState } from "react";

/** The reader is more than 60% of a screen above the end, as on the iPhone: the scroll-to-bottom button shows. */
export function isAway(el: { scrollHeight: number; scrollTop: number; clientHeight: number }): boolean {
  return el.scrollHeight - el.scrollTop - el.clientHeight > el.clientHeight * 0.6;
}

/** Whether the feed is scrolled up, and one click back down: the smooth scroll aims at the end as it was, so once it
 * settles a jump lands on the end as it is now. */
export function useScrollDown(ref: RefObject<HTMLElement | null>) {
  const [away, setAway] = useState(false);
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
  return { away, down };
}
