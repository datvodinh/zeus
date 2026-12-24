import { cx, Icon, LiveScreen } from "@app/ui";
import { type PointerEvent, useRef, useState } from "react";
import { useScreen } from "../../hooks/machines/useScreen.ts";
import { useView } from "../../hooks/useClient.ts";
import { navigate, usePath } from "../../lib/router.ts";
import { closePip, nearestCorner, settlePip, usePip } from "../../lib/window/pip.ts";
import { rootZoom } from "../../lib/window/textSize.ts";

const SLIP = 4;

export function PipHost() {
  const pip = usePip();
  const path = usePath();
  if (!pip.thread || path.startsWith(`/t/${pip.thread}`)) return null;
  return <PipTile key={pip.thread} thread={pip.thread} corner={pip.corner} />;
}

export function PipTile({ thread, corner }: { thread: string; corner: string }) {
  const { thread: t, screen } = useView([`thread:${thread}`], (c) => c.core.thread(thread));
  const frame = useScreen(screen?.run, !!screen?.live);
  const [drag, setDrag] = useState({ x: 0, y: 0 });
  const grip = useRef<{ x: number; y: number; moved: boolean } | null>(null);
  const zoom = rootZoom();
  const held = drag.x !== 0 || drag.y !== 0;
  const open = () => {
    closePip();
    navigate(`/t/${thread}`);
  };
  const down = (e: PointerEvent<HTMLDivElement>) => {
    if ((e.target as HTMLElement).closest("button")) return;
    if (e.currentTarget.isConnected && e.isTrusted) e.currentTarget.setPointerCapture(e.pointerId);
    grip.current = { x: e.clientX, y: e.clientY, moved: false };
  };
  const move = (e: PointerEvent<HTMLDivElement>) => {
    const g = grip.current;
    if (!g) return;
    const d = { x: e.clientX - g.x, y: e.clientY - g.y };
    if (Math.abs(d.x) + Math.abs(d.y) > SLIP) g.moved = true;
    if (g.moved) setDrag(d);
  };
  const up = (e: PointerEvent<HTMLDivElement>) => {
    const g = grip.current;
    grip.current = null;
    if (!g) return;
    if (!g.moved) return open();
    const r = e.currentTarget.getBoundingClientRect();
    settlePip(nearestCorner(r.left + r.width / 2, r.top + r.height / 2, innerWidth, innerHeight));
    setDrag({ x: 0, y: 0 });
  };
  return (
    <div
      className={cx("pip", `at-${corner}`, held && "held-by-you")}
      style={held ? { translate: `${drag.x / zoom}px ${drag.y / zoom}px` } : undefined}
      role="button"
      tabIndex={0}
      aria-label={`Open ${t?.title ?? "the thread"}`}
      onPointerDown={down}
      onPointerMove={move}
      onPointerUp={up}
      onKeyDown={(e) => {
        if (e.key === "Enter" && e.target === e.currentTarget) open();
      }}
      data-testid="pip"
      data-corner={corner}
    >
      <LiveScreen src={screen?.live ? frame?.url : undefined} />
      <span className="says-it">
        <span className="grow one">{screen?.caption || t?.title}</span>
        {t && t.planTotal > 0 && <span className="num">{`${t.planNow}/${t.planTotal}`}</span>}
      </span>
      <button
        type="button"
        className="pip-x press"
        aria-label="Close"
        onClick={() => closePip()}
        data-testid="pip-close"
      >
        <Icon name="x" size={12} />
      </button>
    </div>
  );
}
