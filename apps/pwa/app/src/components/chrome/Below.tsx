import { type ReactNode, useLayoutEffect, useRef } from "react";
import { sized } from "../../lib/window/sized.ts";

export function Below({ children }: { children: ReactNode }) {
  const box = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const el = box.current;
    const page = el?.closest<HTMLElement>(".page");
    if (!el || !page) return;
    const off = sized(el, () => page.style.setProperty("--top", `${el.offsetHeight}px`));
    return () => {
      off();
      page.style.removeProperty("--top");
    };
  }, []);
  return (
    <div className="below" ref={box}>
      {children}
    </div>
  );
}
