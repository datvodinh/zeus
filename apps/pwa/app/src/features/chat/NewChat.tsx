import type { Look } from "@app/ui";
import { type ReactNode, useLayoutEffect, useRef } from "react";
import { Face } from "../../components/glass/index.ts";
import { useFades } from "../../hooks/page/useFades.ts";
import { sized } from "../../lib/window/sized.ts";

export function NewChat({ name, look, away }: { name: string; look: Look; away: string }) {
  const box = useRef<HTMLDivElement>(null);
  const stage = useRef<HTMLDivElement>(null);
  useFades(box);
  useLayoutEffect(() => {
    const el = stage.current;
    const face = el?.firstElementChild;
    if (!el || !(face instanceof HTMLElement)) return;
    return sized(el, () => {
      const fit = face.offsetHeight ? el.offsetHeight / face.offsetHeight : 1;
      el.style.setProperty("--fit", `${Math.min(1, fit)}`);
    });
  }, []);
  return (
    <div className="center first" ref={box} data-testid="new-chat">
      <div className="yields" ref={stage}>
        <Face look={look} mood={away ? "sleep" : "hello"} whole />
      </div>
      <b className="t-title" data-testid="new-chat-line">
        {name}
      </b>
      {away && <p className="t-body t2">Its messages are on {away}, which is offline.</p>}
    </div>
  );
}

export function First({ children }: { children: ReactNode }) {
  const box = useRef<HTMLDivElement>(null);
  useFades(box);
  useLayoutEffect(() => {
    const el = box.current;
    const page = el?.closest<HTMLElement>(".page");
    if (!el || !page) return;
    const off = sized(el, () => page.style.setProperty("--first", `${el.offsetHeight}px`));
    return () => {
      off();
      page.style.removeProperty("--first");
    };
  }, []);
  return (
    <div className="starts" ref={box} data-testid="first-messages">
      {children}
    </div>
  );
}

const starts = ["Look around the code", "Run the tests", "What changed this week?"];

export function Starts({ onSend }: { onSend: (text: string) => void }) {
  return starts.map((s) => (
    <button
      key={s}
      type="button"
      className="press ghost"
      onClick={() => onSend(s)}
      data-testid="first-message"
    >
      {s}
    </button>
  ));
}
