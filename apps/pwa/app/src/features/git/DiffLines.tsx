import type { ChangedFile } from "@app/protocol";
import { cx } from "@app/ui";
import { type PointerEvent as ReactPointerEvent, useEffect, useMemo, useRef, useState } from "react";
import { Lines } from "../../components/git/Lines.tsx";
import { openMenu, useMenu } from "../../components/menu/menu.ts";
import { holdMs } from "../../components/menu/useHold.ts";
import { type Line, type Pair, patchLines, splitLines } from "../../lib/git.ts";
import { holdQuote } from "../../lib/quotes.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { noLines } from "./words.ts";

function quoteOf(path: string, lines: Line[]) {
  const after = lines.filter((l) => l.kind !== "del");
  const used = after.length ? after : lines;
  const side = after.length ? "new" : "old";
  const at = used.map((l) => (side === "new" ? l.new : l.old));
  return {
    path,
    side,
    startLine: Math.min(...at),
    endLine: Math.max(...at),
    text: used.map((l) => l.text).join("\n"),
  };
}

const MENU = "ask-menu";

function useLineHold(file: ChangedFile, lines: Line[], thread?: string) {
  const box = useRef<HTMLDivElement>(null);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const holding = useRef(false);
  const asking = useRef(false);
  const [held, setHeld] = useState<[number, number]>();
  const menu = useMenu();
  const asks = menu?.testId === MENU;

  useEffect(() => {
    if (asks) asking.current = true;
    else if (asking.current) {
      asking.current = false;
      setHeld(undefined);
    }
  }, [asks]);
  useEffect(() => {
    const el = box.current;
    if (!el) return;
    const still = (e: TouchEvent) => {
      if (holding.current) e.preventDefault();
    };
    el.addEventListener("touchmove", still, { passive: false });
    return () => el.removeEventListener("touchmove", still);
  }, []);

  const at = (e: { clientX: number; clientY: number }) => {
    const row = document.elementFromPoint(e.clientX, e.clientY)?.closest<HTMLElement>("[data-line]");
    return row && box.current?.contains(row) ? Number(row.dataset.line) : -1;
  };
  const start = (i: number) => {
    holding.current = true;
    setHeld([i, i]);
  };
  const lo = held ? Math.min(...held) : -1;
  const hi = held ? Math.max(...held) : -1;

  const ask = () => {
    const row = box.current?.querySelector<HTMLElement>(`[data-line="${hi}"]`);
    const picked = lines.slice(lo, hi + 1).filter((l) => l.kind !== "hunk");
    if (!row || !picked.length) return setHeld(undefined);
    openMenu({
      from: row,
      label: "Lines",
      testId: MENU,
      items: [
        ...(thread
          ? [
              {
                label: "Ask the Thread",
                testId: "ask-thread",
                onSelect: () => {
                  holdQuote(thread, quoteOf(file.path, picked));
                  navigate(`/t/${thread}`);
                },
              },
            ]
          : []),
        {
          label: "Copy",
          testId: "copy-lines",
          onSelect: () =>
            void navigator.clipboard.writeText(picked.map((l) => l.text).join("\n")).then(
              () => toast("Copied"),
              () => toast("Couldn’t copy"),
            ),
        },
      ],
    });
  };

  return {
    isHeld: (i: number) => i >= lo && i <= hi,
    well: {
      ref: box,
      onPointerDown: (e: ReactPointerEvent) => {
        const i = at(e);
        if (i < 0) return;
        if (e.pointerType !== "mouse") {
          clearTimeout(timer.current);
          timer.current = setTimeout(() => start(i), holdMs);
        } else if (e.button === 0 && (e.target as Element).closest(".cl > i")) {
          e.preventDefault();
          start(i);
        }
      },
      onPointerMove: (e: ReactPointerEvent) => {
        if (!holding.current) {
          if (e.pointerType !== "mouse") clearTimeout(timer.current);
          return;
        }
        const i = at(e);
        if (i >= 0) setHeld((h) => h && [h[0], i]);
      },
      onPointerUp: () => {
        clearTimeout(timer.current);
        if (!holding.current) return;
        holding.current = false;
        ask();
      },
      onPointerCancel: () => {
        clearTimeout(timer.current);
        holding.current = false;
        setHeld(undefined);
      },
    },
  };
}

function Half({ l, i, side, held }: { l?: Line; i: number; side: "old" | "new"; held: boolean }) {
  if (!l) return <div className="cl void" />;
  return (
    <div
      className={cx("cl", l.kind !== "same" && l.kind)}
      data-line={i}
      data-held={held || undefined}
      data-testid="diff-line"
    >
      <i>{l[side]}</i>
      <span>{l.text || " "}</span>
    </div>
  );
}

export function DiffLines({ file, split, thread }: { file: ChangedFile; split?: boolean; thread?: string }) {
  const lines = useMemo(() => patchLines(file.patch), [file.patch]);
  const { well, isHeld } = useLineHold(file, lines, thread);
  if (!lines.length)
    return (
      <p className="diff-none t-sub t2" data-testid="diff">
        {noLines(file)}
      </p>
    );
  const index = new Map(lines.map((l, i) => [l, i]));
  const half = (p: Pair, side: "left" | "right") => {
    const l = p[side];
    const i = l ? (index.get(l) ?? -1) : -1;
    return <Half l={l} i={i} side={side === "left" ? "old" : "new"} held={isHeld(i)} />;
  };
  return (
    <div className="diff-well" {...well} data-testid="diff">
      {split ? (
        <div className="lines-of split">
          {splitLines(lines).map((p, k) =>
            p.hunk ? (
              (k > 0 || p.hunk.text) && (
                <div key={k} className="hunk">
                  {p.hunk.text}
                </div>
              )
            ) : (
              <div key={k} className="halves">
                {half(p, "left")}
                {half(p, "right")}
              </div>
            ),
          )}
        </div>
      ) : (
        <Lines
          lines={lines}
          attrs={(_, i) => ({
            "data-line": i,
            "data-testid": "diff-line",
            "data-held": isHeld(i) || undefined,
          })}
        />
      )}
      {file.truncated && <p className="diff-none t-sub t2">The rest is too large to show</p>}
    </div>
  );
}
