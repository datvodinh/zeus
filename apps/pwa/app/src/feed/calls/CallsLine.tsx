import type { StepRowVm } from "@app/client";
import { Dots, Icon } from "@app/ui";
import { useEffect, useRef, useState } from "react";
import { useWideWindow } from "../../hooks/useWide.ts";
import { CallsPanel, codeKinds, type Open } from "./CallsPanel.tsx";
import { CallsPopover } from "./CallsPopover.tsx";
import { CallsSheet } from "./CallsSheet.tsx";
import type { CallsRow, Entry } from "./group.ts";
import { kindOf, type Live, lineWords, shown } from "./words.ts";

/** What a feed's lines need from their thread. */
export interface CallsAt {
  thread: string;
  live: Live;
  onLook?: (step: StepRowVm) => void;
}

const typingIn = (t: EventTarget | null) =>
  t instanceof HTMLElement && (t.isContentEditable || t.tagName === "INPUT" || t.tagName === "TEXTAREA");

/** The arrow keys of a group's popover: up and down move, Return or right opens, left goes back, Escape closes. */
function useKeys(open: Open | null, list: Entry[], set: (o: Open | null) => void, on: boolean) {
  const state = useRef({ open, list });
  useEffect(() => {
    state.current = { open, list };
  });
  useEffect(() => {
    if (!on) return;
    const key = (e: KeyboardEvent) => {
      const { open: o, list: rows } = state.current;
      if (!o) return;
      const take = (next: Open | null) => {
        e.preventDefault();
        e.stopPropagation();
        set(next);
      };
      if (e.key === "Escape") return take(null);
      if (typingIn(e.target)) return;
      const solo = o.solo && rows.length <= 1;
      if (e.key === "ArrowLeft" && o.call && !solo) {
        return take({ ...o, call: null, sel: rows.findIndex((r) => r.id === o.call) });
      }
      if (o.call || !rows.length) return;
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        const step = e.key === "ArrowDown" ? 1 : -1;
        const from = o.sel < 0 ? (step > 0 ? -1 : 0) : o.sel;
        return take({ ...o, sel: (from + step + rows.length) % rows.length });
      }
      const row = rows[o.sel];
      if ((e.key === "Enter" || e.key === "ArrowRight") && row) take({ ...o, call: row.id });
    };
    window.addEventListener("keydown", key, true);
    return () => window.removeEventListener("keydown", key, true);
  }, [on, set]);
}

/** A run of calls as one gray line: what they did, the running one by name with the dots, failures in red.
 * It opens the group's calls in a popover beside it from 700 wide and in a sheet under that. */
export function CallsLine({ row, at }: { row: CallsRow; at: CallsAt }) {
  const [open, setOpen] = useState<Open | null>(null);
  const line = useRef<HTMLButtonElement>(null);
  const wide = useWideWindow();
  const list = shown(row.entries, at.live);
  useKeys(open, list, setOpen, wide && !!open);
  const words = lineWords(row.entries, at.live);
  if (!words) return null;
  const toggle = (keys: boolean) => {
    if (open) return setOpen(null);
    // One call opens straight to its page. A computer step has none: its row shows the screen as it was.
    const [first] = list;
    const paged = first && !(first.kind === "call" && kindOf(first.tool) === "computer");
    const only = list.length === 1 && paged ? first : undefined;
    setOpen({ call: only?.id ?? null, solo: !!only, sel: keys && !only ? 0 : -1 });
  };
  const page = open?.call ? list.find((e) => e.id === open.call) : undefined;
  const code = page?.kind === "call" && codeKinds.has(kindOf(page.tool));
  const panel = open && (
    <CallsPanel
      entries={list}
      open={open}
      thread={at.thread}
      live={at.live}
      onOpen={(call) =>
        setOpen({ ...open, call, sel: call ? open.sel : list.findIndex((e) => e.id === open.call) })
      }
      onLook={at.onLook}
      onClose={() => setOpen(null)}
      sheet={!wide}
    />
  );
  return (
    <>
      <button
        type="button"
        ref={line}
        className={`cline${words.running ? " run" : ""}${open ? " on" : ""}`}
        aria-expanded={!!open}
        onClick={(e) => toggle(e.detail === 0)}
        data-calls={row.entries.map((e) => e.id).join(" ")}
        data-testid="calls-line"
      >
        <span className="w">{words.words}</span>
        {words.failed && (
          <span className="fl">
            <span className="sep">·</span>
            <Icon name="x" size="xs" />
            {words.failed}
          </span>
        )}
        {words.running && <Dots small />}
        <Icon name="chevR" size="xs" className="cv" />
      </button>
      {panel &&
        (wide ? (
          <CallsPopover anchor={line} width={code ? 640 : 420} onClose={() => setOpen(null)}>
            {panel}
          </CallsPopover>
        ) : (
          <CallsSheet onClose={() => setOpen(null)}>{panel}</CallsSheet>
        ))}
    </>
  );
}
