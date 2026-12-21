import { Sheet } from "@app/ui";
import { type ReactNode, useEffect, useLayoutEffect, useRef } from "react";
import { useWideWindow } from "../../hooks/useWide.ts";

const WIDTH = 380;
const GAP = 8;
const EDGE = 12;
const TALL = 600;
const ARROW = 9;

/** What holds a project's Settings: a popover under the chat's title on a wide window, where the title opened it,
 * and a sheet on a phone (design system 03, The desk). */
export function SettingsFrame({
  onClose,
  foot,
  children,
}: {
  onClose: () => void;
  foot: ReactNode;
  children: ReactNode;
}) {
  const wide = useWideWindow();
  const title = wide ? document.querySelector<HTMLElement>(".chatbar .pcap") : null;
  if (!title) {
    return (
      <Sheet title="Settings" onClose={onClose}>
        <div className="col psform" data-testid="project-settings">
          {children}
          {foot}
        </div>
      </Sheet>
    );
  }
  return (
    <TitlePopover title={title} onClose={onClose} foot={foot}>
      {children}
    </TitlePopover>
  );
}

function TitlePopover({
  title,
  onClose,
  foot,
  children,
}: {
  title: HTMLElement;
  onClose: () => void;
  foot: ReactNode;
  children: ReactNode;
}) {
  const pop = useRef<HTMLDivElement>(null);
  const arrow = useRef<HTMLSpanElement>(null);
  useEffect(() => {
    const k = (e: globalThis.KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [onClose]);
  useLayoutEffect(() => {
    const el = pop.current;
    if (!el) return;
    const apply = () => {
      const r = title.getBoundingClientRect();
      const left = Math.max(EDGE, Math.min(r.left, innerWidth - WIDTH - EDGE));
      const top = r.bottom + GAP;
      el.style.left = `${left}px`;
      el.style.top = `${top}px`;
      el.style.maxHeight = `${Math.min(TALL, innerHeight - top - EDGE)}px`;
      if (arrow.current) arrow.current.style.left = `${r.left - left + ARROW}px`;
    };
    apply();
    window.addEventListener("resize", apply);
    return () => window.removeEventListener("resize", apply);
  }, [title]);
  return (
    <>
      <div className="mdim clear" onClick={onClose} onKeyDown={() => {}} />
      <div
        className="msheet ppop"
        role="dialog"
        aria-label="Project Settings"
        ref={pop}
        data-testid="project-settings"
      >
        <span className="carr" ref={arrow} />
        <div className="ppin col psform">{children}</div>
        <div className="ppfoot">{foot}</div>
      </div>
    </>
  );
}
