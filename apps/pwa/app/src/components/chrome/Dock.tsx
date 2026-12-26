import { cx, Icon } from "@app/ui";
import { type ReactNode, useLayoutEffect, useRef } from "react";

export interface Down {
  away: boolean;
  fresh?: boolean;
  down: () => void;
}

const dockIn = (box: HTMLElement | null) => box?.querySelector<HTMLElement>(":scope > .dock") ?? null;
const asksIn = (box: HTMLElement) => dockIn(box)?.classList.contains("asks") ?? false;

function morph(dock: HTMLElement, from: number) {
  dock.style.setProperty("--from", `${from}px`);
  dock.style.setProperty("--to", `${dock.offsetHeight}px`);
  dock.classList.add("morph");
  const end = (e: AnimationEvent) => {
    if (e.target !== dock) return;
    dock.classList.remove("morph");
    dock.removeEventListener("animationend", end);
  };
  dock.addEventListener("animationend", end);
}

export function Dock({ scroll, children }: { scroll?: Down; children: ReactNode }) {
  const box = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const el = box.current;
    const page = el?.closest<HTMLElement>(".page");
    if (!el || !page) return;
    let high = 0;
    let asked = asksIn(el);
    const fit = () => {
      high = dockIn(el)?.offsetHeight ?? 0;
      page.style.setProperty("--dock", `${el.offsetHeight}px`);
    };
    fit();
    const turned = new MutationObserver(() => {
      const dock = dockIn(el);
      const asks = asksIn(el);
      if (dock && high && asks !== asked) morph(dock, high);
      asked = asks;
    });
    turned.observe(el, { childList: true });
    const sized = typeof ResizeObserver === "undefined" ? null : new ResizeObserver(fit);
    sized?.observe(el);
    return () => {
      turned.disconnect();
      sized?.disconnect();
    };
  }, []);
  return (
    <div className="dockwrap" ref={box}>
      {scroll && <ScrollDown {...scroll} />}
      {children}
    </div>
  );
}

function ScrollDown({ away, fresh, down }: Down) {
  return (
    <button
      type="button"
      className={cx("glass press ib down", fresh && "fresh", away && "on")}
      aria-label="Scroll to Bottom"
      aria-hidden={!away}
      tabIndex={away ? 0 : -1}
      onClick={down}
      data-testid="scroll-to-bottom"
    >
      <Icon name="down" size={fresh ? 17 : 20} />
      {fresh && <span>New</span>}
    </button>
  );
}
