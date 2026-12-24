import { cx, Icon, lookOf, useLeave } from "@app/ui";
import { type KeyboardEvent, useEffect, useRef, useState } from "react";
import { Face } from "../../components/glass/index.ts";
import { type Hit, paletteHits } from "../../components/search/hits.ts";
import { Marked } from "../../components/search/Marked.tsx";
import { openHit } from "../../components/search/openHit.ts";
import { useSearchHits } from "../../components/search/useSearchHits.ts";
import { useProjects } from "../../hooks/useProjects.ts";

export function Palette({ project, onClose }: { project?: string; onClose: () => void }) {
  const { projects } = useProjects();
  const [q, setQ] = useState("");
  const [at, setAt] = useState(0);
  const box = useRef<HTMLDivElement>(null);
  const list = useRef<HTMLDivElement>(null);
  useLeave(box, 160);
  const hits = paletteHits(q, useSearchHits(q), projects, project);
  const go = (h?: Hit) => {
    if (!h) return;
    onClose();
    openHit(h, q);
  };
  const move = (to: number) => {
    const next = Math.max(0, Math.min(to, hits.length - 1));
    setAt(next);
    list.current?.children[next]?.scrollIntoView({ block: "nearest" });
  };
  const key = (e: KeyboardEvent) => {
    const step = e.key === "ArrowDown" ? 1 : e.key === "ArrowUp" ? -1 : 0;
    if (step) move(at + step);
    else if (e.key === "Enter" && !e.nativeEvent.isComposing) go(hits[at]);
    else return;
    e.preventDefault();
  };
  useEffect(() => {
    const esc = (e: globalThis.KeyboardEvent) => {
      if (e.key !== "Escape") return;
      e.preventDefault();
      onClose();
    };
    window.addEventListener("keydown", esc);
    return () => window.removeEventListener("keydown", esc);
  }, [onClose]);
  return (
    <div className="palbox" data-testid="palette">
      <div className="dim" aria-hidden="true" onPointerDown={onClose} />
      <div ref={box} className="glass palette" role="dialog" aria-label="Search" data-testid="search">
        <label className="pal-in">
          <Icon name="search" size={18} />
          <input
            aria-label="Search"
            placeholder="Search"
            value={q}
            autoFocus
            spellCheck={false}
            autoComplete="off"
            onChange={(e) => {
              setQ(e.target.value);
              setAt(0);
            }}
            onKeyDown={key}
          />
        </label>
        <div className="hits" ref={list}>
          {hits.map((h, i) => (
            <HitRow key={h.id} h={h} q={q} on={i === at} onHover={() => setAt(i)} onPick={() => go(h)} />
          ))}
        </div>
      </div>
    </div>
  );
}

function HitRow({
  h,
  q,
  on,
  onHover,
  onPick,
}: {
  h: Hit;
  q: string;
  on: boolean;
  onHover: () => void;
  onPick: () => void;
}) {
  const { projects } = useProjects();
  const p = projects.find((x) => x.id === h.project);
  return (
    <button
      type="button"
      className={cx("lrow", on && "on")}
      onPointerMove={() => !on && onHover()}
      onClick={onPick}
      data-testid={`search-${h.kind}`}
    >
      {p ? (
        <Face look={lookOf(p.id, p.avatar)} />
      ) : (
        <span className="gl">{h.icon && <Icon name={h.icon} size={16} />}</span>
      )}
      <span className="grow one">
        <span className="t-strong">
          <Marked text={h.title} q={h.kind === "new" ? "" : q} />
        </span>
        {h.sub && <span className="t2">{h.sub}</span>}
      </span>
      <span className="t3 t-small num">{on ? <kbd>↩</kbd> : h.mark}</span>
    </button>
  );
}
