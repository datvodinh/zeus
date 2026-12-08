import type { ChangedFile } from "@app/protocol";
import { Icon } from "@app/ui";
import { type PointerEvent as ReactPointerEvent, useEffect, useMemo, useRef, useState } from "react";
import { type Line, patchLines, splitLines } from "../../lib/git.ts";
import { holdQuote } from "../../lib/quotes.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";

const holdMs = 400;

/** The lines held, as the quote the thread gets: numbered as after the change unless only removed lines are held. */
function quoteOf(path: string, lines: Line[]) {
  const real = lines.filter((l) => l.kind !== "hunk");
  const after = real.filter((l) => l.kind !== "del");
  const side = after.length ? "new" : "old";
  const used = after.length ? after : real;
  const ns = used.map((l) => (side === "new" ? l.new : l.old));
  return {
    path,
    side,
    startLine: Math.min(...ns),
    endLine: Math.max(...ns),
    text: used.map((l) => l.text).join("\n"),
  };
}

const sign = (l: Line) => (l.kind === "add" ? "+" : l.kind === "del" ? "−" : "");

const hunk = (l: Line, key: number) => (
  <div className="gl hunk" key={key}>
    @@ {l.text}
  </div>
);

/** One file's changed lines in a well that scrolls sideways as one block. Hold lines to ask the thread about them. */
export function DiffLines({
  file,
  split,
  thread,
}: {
  file: ChangedFile;
  split?: boolean;
  /** Who to ask. */
  thread?: string;
}) {
  const lines = useMemo(() => patchLines(file.patch), [file.patch]);
  const well = useRef<HTMLDivElement>(null);
  const [held, setHeld] = useState<{ from: number; to: number; done: boolean } | null>(null);
  const [top, setTop] = useState(0);
  const press = useRef<{ timer: ReturnType<typeof setTimeout> | undefined; on: boolean }>({
    timer: undefined,
    on: false,
  });

  useEffect(() => {
    if (!held?.done) return;
    const drop = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !(e.target as Element).closest(".gask"))
        setHeld(null);
    };
    window.addEventListener("keydown", drop);
    window.addEventListener("pointerdown", drop);
    return () => {
      window.removeEventListener("keydown", drop);
      window.removeEventListener("pointerdown", drop);
    };
  }, [held?.done]);
  // While lines are being held the page must not scroll under the finger.
  useEffect(() => {
    const el = well.current;
    if (!el) return;
    const stop = (e: TouchEvent) => press.current.on && e.preventDefault();
    el.addEventListener("touchmove", stop, { passive: false });
    return () => el.removeEventListener("touchmove", stop);
  }, []);

  const at = (e: { clientX: number; clientY: number }) => {
    const row = document.elementFromPoint(e.clientX, e.clientY)?.closest("[data-i]");
    return row && well.current?.contains(row) ? Number((row as HTMLElement).dataset.i) : -1;
  };
  const start = (i: number) => {
    press.current.on = true;
    setHeld({ from: i, to: i, done: false });
  };
  const down = (e: ReactPointerEvent) => {
    const i = at(e);
    if (i < 0 || lines[i]?.kind === "hunk") return;
    if (e.pointerType === "mouse") {
      if (e.button === 0 && (e.target as Element).closest(".no")) {
        e.preventDefault();
        start(i);
      }
      return;
    }
    clearTimeout(press.current.timer);
    press.current.timer = setTimeout(() => start(i), holdMs);
  };
  const move = (e: ReactPointerEvent) => {
    if (!press.current.on) {
      if (e.pointerType !== "mouse") clearTimeout(press.current.timer);
      return;
    }
    const i = at(e);
    if (i >= 0) setHeld((h) => h && { ...h, to: i });
  };
  const up = () => {
    clearTimeout(press.current.timer);
    if (!press.current.on || !held) return;
    press.current.on = false;
    const row = well.current?.querySelector<HTMLElement>(`[data-i="${Math.max(held.from, held.to)}"]`);
    setTop(row ? row.offsetTop + row.offsetHeight + 8 : 0);
    setHeld({ ...held, done: true });
  };

  if (!lines.length)
    return (
      <div className="gwell none" data-testid="diff">
        {file.binary ? "Binary file" : file.truncated ? "Too large to show" : "No changed lines"}
      </div>
    );
  const lo = held ? Math.min(held.from, held.to) : -1;
  const hi = held ? Math.max(held.from, held.to) : -1;
  const on = (i: number) => i >= lo && i <= hi && lines[i]?.kind !== "hunk";
  const pick = () => lines.slice(lo, hi + 1);
  const ask = () => {
    if (!thread) return;
    holdQuote(thread, quoteOf(file.path, pick()));
    setHeld(null);
    navigate(`/t/${thread}`);
  };
  const copy = () => {
    void navigator.clipboard
      .writeText(
        pick()
          .filter((l) => l.kind !== "hunk")
          .map((l) => l.text)
          .join("\n"),
      )
      .then(() => toast("Copied"));
    setHeld(null);
  };
  const cell = (l: Line | undefined, i: number, side: "old" | "new") =>
    l ? (
      <div className={`gl ${l.kind}${on(i) ? " held" : ""}`} data-i={i} data-testid="diff-line">
        <span className="no">{(side === "old" ? l.old : l.new) || l.old}</span>
        <span className="sg">{sign(l)}</span>
        <span className="tx">{l.text || " "}</span>
      </div>
    ) : (
      <div className="gl empty" />
    );
  const index = new Map(lines.map((l, i) => [l, i]));
  return (
    <div
      className={split ? "gwell split" : "gwell"}
      ref={well}
      onPointerDown={down}
      onPointerMove={move}
      onPointerUp={up}
      onPointerCancel={up}
      data-testid="diff"
    >
      <div className="grows">
        {split
          ? splitLines(lines).map((p, k) =>
              p.hunk ? (
                hunk(p.hunk, k)
              ) : (
                <div className="gpair" key={k}>
                  {cell(p.left, p.left ? (index.get(p.left) ?? -1) : -1, "old")}
                  {cell(p.right, p.right ? (index.get(p.right) ?? -1) : -1, "new")}
                </div>
              ),
            )
          : lines.map((l, i) =>
              l.kind === "hunk" ? (
                hunk(l, i)
              ) : (
                <div key={i}>{cell(l, i, l.kind === "del" ? "old" : "new")}</div>
              ),
            )}
      </div>
      {file.truncated && <div className="gcut">The rest is too large to show</div>}
      {held?.done && (
        <div className="gask glass" role="menu" style={{ top }} data-testid="ask-menu">
          {thread && (
            <button type="button" role="menuitem" onClick={ask} data-testid="ask-thread">
              Ask the Thread
              <Icon name="reply" size="s" />
            </button>
          )}
          <button type="button" role="menuitem" onClick={copy} data-testid="copy-lines">
            Copy
            <Icon name="copy" size="s" />
          </button>
        </div>
      )}
    </div>
  );
}
