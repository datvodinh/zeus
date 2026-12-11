import { Icon } from "@app/ui";
import { type CSSProperties, type KeyboardEvent, useEffect, useLayoutEffect, useRef, useState } from "react";
import { rootZoom } from "../../lib/textSize.ts";
import { closeMenu, type MenuSpec, useMenu } from "./menu.ts";

export const reactions = ["👍", "❤️", "⚠️", "🎉", "👀"] as const;

const gap = 8;
const edge = 12;
const clamp = (v: number, lo: number, hi: number) => Math.max(lo, Math.min(v, hi));

function run(f: () => void) {
  closeMenu();
  f();
}

/** Where the panel goes: at the pointer for a click, beside what was held for a finger, always inside the window. */
export function place(
  m: MenuSpec,
  w: number,
  h: number,
  vw: number,
  vh: number,
): { left: number; top: number } {
  if (!m.touch) {
    const left = m.x + w + edge > vw ? m.x - w : m.x;
    const top = m.y + h + edge > vh ? m.y - h : m.y;
    return { left: clamp(left, edge, vw - w - edge), top: clamp(top, edge, vh - h - edge) };
  }
  const a = m.anchor;
  const right = a.left + a.width / 2 > vw / 2;
  const left = clamp(right ? a.right - w : a.left, edge, vw - w - edge);
  if (a.bottom + gap + h + edge <= vh) return { left, top: a.bottom + gap };
  if (a.top - gap - h >= edge) return { left, top: a.top - gap - h };
  return { left, top: clamp(vh - h - edge, edge, vh) };
}

/** The pointer and the anchor on the page's own scale: under Text size they come on the screen's (spike S2). */
export function unzoom(m: MenuSpec, z: number): MenuSpec {
  if (z === 1) return m;
  const a = m.anchor;
  const anchor = {
    left: a.left / z,
    top: a.top / z,
    right: a.right / z,
    bottom: a.bottom / z,
    width: a.width / z,
    height: a.height / z,
  };
  return { ...m, x: m.x / z, y: m.y / z, anchor: anchor as DOMRect };
}

/** The glass menu (design system 45): at the pointer with no dim for a right-click, as on the Mac; for a hold the
 * page dims, never blurs, except what was held, and the menu opens beside it. */
export function ContextMenuHost() {
  const m = useMenu();
  const panel = useRef<HTMLDivElement>(null);
  const [at, setAt] = useState<{ left: number; top: number } | null>(null);
  useLayoutEffect(() => {
    const el = panel.current;
    if (!m || !el) {
      setAt(null);
      return;
    }
    const z = rootZoom();
    setAt(
      place(unzoom(m, z), el.offsetWidth, el.offsetHeight, window.innerWidth / z, window.innerHeight / z),
    );
  }, [m]);
  useEffect(() => {
    if (!m) return;
    const down = (e: Event) => {
      if (!panel.current?.contains(e.target as Node)) closeMenu();
    };
    const key = (e: globalThis.KeyboardEvent) => e.key === "Escape" && closeMenu();
    const t = setTimeout(() => {
      window.addEventListener("pointerdown", down, true);
      window.addEventListener("contextmenu", down, true);
    }, 0);
    window.addEventListener("keydown", key);
    window.addEventListener("resize", closeMenu);
    window.addEventListener("wheel", closeMenu, { passive: true });
    window.addEventListener("blur", closeMenu);
    return () => {
      clearTimeout(t);
      window.removeEventListener("pointerdown", down, true);
      window.removeEventListener("contextmenu", down, true);
      window.removeEventListener("keydown", key);
      window.removeEventListener("resize", closeMenu);
      window.removeEventListener("wheel", closeMenu);
      window.removeEventListener("blur", closeMenu);
    };
  }, [m]);
  useEffect(() => {
    // The panel takes the arrow keys; no item lights up until the pointer or a key picks one, as on the Mac.
    if (at && !m?.touch) panel.current?.focus({ preventScroll: true });
  }, [at, m]);
  if (!m) return null;
  const arrows = (e: KeyboardEvent) => {
    if (e.key !== "ArrowDown" && e.key !== "ArrowUp") return;
    e.preventDefault();
    const all = [...(panel.current?.querySelectorAll<HTMLElement>("[role=menuitem]") ?? [])];
    const i = all.indexOf(document.activeElement as HTMLElement);
    const next = i < 0 ? (e.key === "ArrowDown" ? 0 : -1) : i + (e.key === "ArrowDown" ? 1 : -1);
    all[(next + all.length) % all.length]?.focus();
  };
  const a = unzoom(m, rootZoom()).anchor;
  const hole: CSSProperties = { left: a.left, top: a.top, width: a.width, height: a.height };
  return (
    <div className={m.touch ? "cmenu-layer touch" : "cmenu-layer"}>
      {m.touch && <div className="cmenu-hole" style={hole} aria-hidden="true" />}
      <div
        ref={panel}
        className="cmenu"
        role="menu"
        tabIndex={-1}
        style={at ? { left: at.left, top: at.top } : { left: 0, top: 0, visibility: "hidden" }}
        data-origin={m.touch && a.top > (at?.top ?? 0) ? "bottom" : "top"}
        onKeyDown={arrows}
        data-testid={m.testId ?? "context-menu"}
      >
        {m.peek && <div className="cmenu-peek">{m.peek}</div>}
        {m.reactions && (
          <div className="cmenu-react" data-testid="menu-reactions">
            {reactions.map((e) => (
              <button
                key={e}
                type="button"
                role="menuitem"
                className={m.reactions?.given(e) ? "on" : undefined}
                aria-label={e}
                onClick={() => run(() => m.reactions?.pick(e))}
              >
                {e}
              </button>
            ))}
          </div>
        )}
        {m.items.map((it) => (
          <div key={it.label} className="cmenu-group">
            {it.divider && <hr />}
            <button
              type="button"
              role="menuitem"
              className={it.danger ? "danger" : undefined}
              onClick={() => run(it.onSelect)}
              data-testid={it.testId}
            >
              {it.icon && <Icon name={it.icon} size="s" />}
              <span>{it.label}</span>
            </button>
          </div>
        ))}
      </div>
    </div>
  );
}
