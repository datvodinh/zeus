import { cx, Icon, useLeave } from "@app/ui";
import {
  type CSSProperties,
  type KeyboardEvent,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { rootZoom } from "../../lib/window/textSize.ts";
import { closeMenu, type MenuItem, type MenuSpec, useMenu } from "./menu.ts";
import { EDGE, GAP, place, placeReactions, type Spot, unzoom } from "./place.ts";

export const reactions = ["👍", "❤️", "🎉", "👀", "⚠️"] as const;

const spot = (s?: Spot): CSSProperties => s ?? { left: 0, top: 0, visibility: "hidden" };

function run(f: () => void) {
  closeMenu();
  f();
}

export function ContextMenuHost() {
  const m = useMenu();
  return m && <OpenMenu m={m} />;
}

function OpenMenu({ m }: { m: MenuSpec }) {
  const phone = !useWideWindow();
  const panel = useRef<HTMLDivElement>(null);
  const pill = useRef<HTMLDivElement>(null);
  const held = useRef<HTMLDivElement>(null);
  const [at, setAt] = useState<{ menu: Spot; pill: Spot; held: number }>();
  useLeave(panel, 160);
  useLeave(pill, 160);
  const put = useCallback(() => {
    const el = panel.current;
    if (!el) return;
    const z = rootZoom();
    const [vw, vh] = [window.innerWidth / z, window.innerHeight / z];
    let spec = unzoom(m, z);
    let top = spec.anchor.top;
    if (held.current) {
      const h = held.current.offsetHeight;
      top = Math.max(EDGE, Math.min(top, vh - el.offsetHeight - GAP - h - EDGE));
      spec = { ...spec, anchor: { ...rectOf(spec.anchor), top, bottom: top + h, height: h } as DOMRect };
    }
    const menu = place(spec, el.offsetWidth, el.offsetHeight, vw, vh, phone);
    const size = { w: pill.current?.offsetWidth ?? 0, h: pill.current?.offsetHeight ?? 0 };
    const x = m.from || m.touch ? spec.anchor.left + spec.anchor.width / 2 : spec.x;
    el.style.setProperty("--ox", `${Math.max(0, Math.min(x - menu.left, el.offsetWidth))}px`);
    const above = menu.top < (m.touch ? top : spec.y - 1);
    el.style.setProperty("--oy", above && !(m.from && phone && top < vh / 2) ? "100%" : "0%");
    setAt({ menu, pill: placeReactions(spec, menu, size, vw), held: top });
  }, [m, phone]);
  useLayoutEffect(() => {
    put();
    if (!held.current || typeof ResizeObserver !== "function") return;
    const grown = new ResizeObserver(put);
    grown.observe(held.current);
    return () => grown.disconnect();
  }, [put]);
  useEffect(() => outside(m, panel, pill), [m]);
  useEffect(() => {
    m.lit?.toggleAttribute("data-lit", true);
    return () => void m.lit?.toggleAttribute("data-lit", false);
  }, [m]);
  useEffect(() => {
    if (!at || m.touch) return;
    panel.current?.focus({ preventScroll: true });
    panel.current?.querySelector('[aria-checked="true"]')?.scrollIntoView({ block: "nearest" });
  }, [at, m]);

  const react = m.reactions && <Reactions m={m} />;
  const ticks = m.items.some((it) => it.on !== undefined);
  return (
    <>
      {m.touch && !m.peek && <Hole m={m} />}
      {(m.peek && m.touch) || (m.from && phone) ? <Dim /> : null}
      {m.peek && m.touch && (
        <div ref={held} className="held" style={{ top: at?.held, visibility: at ? undefined : "hidden" }}>
          {m.peek}
        </div>
      )}
      {m.touch && react && (
        <div
          ref={pill}
          className="glass react"
          role="menu"
          aria-label="Reactions"
          style={spot(at?.pill)}
          data-testid="menu-reactions"
        >
          {react}
        </div>
      )}
      <div
        ref={panel}
        className={cx("glass menu", ticks && "ticks")}
        role="menu"
        aria-label={m.label}
        tabIndex={-1}
        style={spot(at?.menu)}
        onKeyDown={(e) => arrows(e, panel.current)}
        hidden={m.items.length === 0 && m.touch}
        data-testid={m.testId ?? "context-menu"}
      >
        {!m.touch && react && (
          <div className="react" role="group" aria-label="Reactions" data-testid="menu-reactions">
            {react}
          </div>
        )}
        {m.items.map((it, i) => (
          // oxlint-disable-next-line react/no-array-index-key -- two rows may share a label, and an open menu never reorders
          <Item key={`${i}:${it.label}`} it={it} />
        ))}
      </div>
    </>
  );
}

const rectOf = (r: DOMRect) => ({
  left: r.left,
  top: r.top,
  right: r.right,
  bottom: r.bottom,
  width: r.width,
  height: r.height,
});

function Item({ it }: { it: MenuItem }) {
  return (
    <>
      {it.divider && <hr />}
      <button
        type="button"
        role={it.on === undefined ? "menuitem" : "menuitemradio"}
        aria-checked={it.on}
        className={it.danger ? "red" : undefined}
        disabled={it.disabled}
        onClick={() => run(it.onSelect)}
        data-testid={it.testId}
      >
        <span className="one">{it.label}</span>
        {it.value && <span className="t2 one">{it.value}</span>}
        {it.keys && <span className="k">{it.keys}</span>}
        {it.on && (
          <span className="tick">
            <Icon name="check" size={15} weight={2.6} />
          </span>
        )}
      </button>
    </>
  );
}

function Reactions({ m }: { m: MenuSpec }) {
  return reactions.map((e) => (
    <button
      key={e}
      type="button"
      role="menuitemcheckbox"
      className="press"
      aria-checked={m.reactions?.given(e)}
      aria-label={e}
      onClick={() => run(() => m.reactions?.pick(e))}
    >
      {e}
    </button>
  ));
}

function Dim() {
  const box = useRef<HTMLDivElement>(null);
  useLeave(box, 200);
  return <div ref={box} className="dim over-all" aria-hidden="true" />;
}

function Hole({ m }: { m: MenuSpec }) {
  const box = useRef<HTMLDivElement>(null);
  useLeave(box, 200);
  const z = rootZoom();
  const a = unzoom(m, z).anchor;
  const vw = window.innerWidth / z;
  const round = Number.parseFloat(m.round ?? "0") > 0;
  const pad = round || a.width > vw * 0.7 ? 0 : 8;
  const left = round ? a.left : Math.max(8, a.left - pad);
  const right = round ? a.right : Math.min(vw - 8, a.right + pad);
  return (
    <div
      ref={box}
      className="hole"
      style={{
        left,
        top: a.top - pad,
        width: right - left,
        height: a.height + 2 * pad,
        borderRadius: round ? m.round : undefined,
      }}
      aria-hidden="true"
    />
  );
}

function outside(m: MenuSpec, ...inner: { current: HTMLElement | null }[]) {
  const within = (e: Event) =>
    inner.some((r) => r.current?.contains(e.target as Node)) || !!m.from?.contains(e.target as Node);
  const down = (e: Event) => within(e) || closeMenu();
  const key = (e: globalThis.KeyboardEvent) => {
    if (e.key !== "Escape") return;
    e.preventDefault();
    e.stopPropagation();
    closeMenu();
    m.from?.focus({ preventScroll: true });
  };
  const late = setTimeout(() => {
    window.addEventListener("pointerdown", down, true);
    window.addEventListener("contextmenu", down, true);
  }, 0);
  window.addEventListener("keydown", key, true);
  window.addEventListener("resize", closeMenu);
  window.addEventListener("wheel", down, { passive: true });
  window.addEventListener("blur", closeMenu);
  return () => {
    clearTimeout(late);
    window.removeEventListener("pointerdown", down, true);
    window.removeEventListener("contextmenu", down, true);
    window.removeEventListener("keydown", key, true);
    window.removeEventListener("resize", closeMenu);
    window.removeEventListener("wheel", down);
    window.removeEventListener("blur", closeMenu);
  };
}

function arrows(e: KeyboardEvent, panel: HTMLElement | null) {
  const down = e.key === "ArrowDown" || e.key === "Home";
  if (!down && e.key !== "ArrowUp" && e.key !== "End") return;
  e.preventDefault();
  const all = [...(panel?.querySelectorAll<HTMLElement>('[role^="menuitem"]:not(:disabled)') ?? [])];
  const i = e.key === "Home" || e.key === "End" ? -1 : all.indexOf(document.activeElement as HTMLElement);
  const next = i < 0 ? (down ? 0 : -1) : i + (down ? 1 : -1);
  all[(next + all.length) % all.length]?.focus();
}
