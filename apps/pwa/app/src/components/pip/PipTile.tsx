import { LiveScreen } from "@app/ui";
import { type PointerEvent, useRef, useState } from "react";
import { useView } from "../../hooks/useClient.ts";
import { useScreen } from "../../hooks/useScreen.ts";
import { closePip, nearestCorner, settlePip, usePip } from "../../lib/pip.ts";
import { navigate, usePath } from "../../lib/router.ts";
import { rootZoom } from "../../lib/textSize.ts";
import { planOf } from "../thread/stateLine.ts";

/** Draws the floating tile unless its thread's page is the one showing. */
export function PipHost() {
  const pip = usePip();
  const path = usePath();
  if (!pip.thread || path.startsWith(`/t/${pip.thread}`)) return null;
  return <PipTile key={pip.thread} thread={pip.thread} corner={pip.corner} />;
}

// Copies PipScreen (ThreadLive.swift): the thread's live screen in a corner of the tab, what it does now and the
// plan count; a drag settles it in the nearest corner and a click opens the thread.
export function PipTile({ thread, corner }: { thread: string; corner: string }) {
  const tv = useView([`thread:${thread}`], (c) => c.core.thread(thread));
  const sc = tv.screen;
  const frame = useScreen(sc?.run, !!sc?.live);
  const [drag, setDrag] = useState({ x: 0, y: 0 });
  const from = useRef<{ x: number; y: number; moved: boolean } | null>(null);
  const plan = tv.thread ? planOf(tv.thread) : undefined;
  const z = rootZoom();
  const down = (e: PointerEvent<HTMLDivElement>) => {
    if ((e.target as HTMLElement).closest("button")) return;
    try {
      e.currentTarget.setPointerCapture(e.pointerId);
    } catch {
      // A pointer the browser no longer tracks cannot be captured; the drag still follows it over the tile.
    }
    from.current = { x: e.clientX, y: e.clientY, moved: false };
  };
  const move = (e: PointerEvent<HTMLDivElement>) => {
    const f = from.current;
    if (!f) return;
    const d = { x: e.clientX - f.x, y: e.clientY - f.y };
    if (Math.abs(d.x) + Math.abs(d.y) > 4) f.moved = true;
    if (f.moved) setDrag(d);
  };
  const up = (e: PointerEvent<HTMLDivElement>) => {
    const f = from.current;
    from.current = null;
    if (!f) return;
    if (!f.moved) {
      closePip();
      navigate(`/t/${thread}`);
      return;
    }
    const r = e.currentTarget.getBoundingClientRect();
    settlePip(nearestCorner(r.left + r.width / 2, r.top + r.height / 2, innerWidth, innerHeight));
    setDrag({ x: 0, y: 0 });
  };
  return (
    <div
      className={`pip pip-${corner}`}
      style={
        drag.x || drag.y ? { translate: `${drag.x / z}px ${drag.y / z}px`, transition: "none" } : undefined
      }
      role="button"
      tabIndex={0}
      aria-label={`Open ${tv.thread?.title ?? "the thread"}`}
      onPointerDown={down}
      onPointerMove={move}
      onPointerUp={up}
      onKeyDown={(e) => {
        if (e.key !== "Enter") return;
        closePip();
        navigate(`/t/${thread}`);
      }}
      data-testid="pip"
      data-corner={corner}
    >
      <LiveScreen src={frame?.url} video={frame?.video} live={!!sc?.live && !!frame} caption="" />
      <div className="pip-line">
        {tv.thread?.active && <span className="pip-dot" />}
        <span className="pip-doing">{sc?.caption || tv.thread?.title || ""}</span>
        {plan && <span className="mono pip-count">{plan.count}</span>}
      </div>
      <button
        type="button"
        className="pip-close"
        aria-label="Close"
        onClick={() => closePip()}
        data-testid="pip-close"
      >
        ×
      </button>
    </div>
  );
}
