import type { StepRowVm } from "@app/client";
import { Dots, Icon, type IconName } from "@app/ui";
import type { ReactNode } from "react";
import { useNow } from "../../hooks/useNow.ts";
import { clock } from "../../lib/format.ts";
import { CallPage } from "./CallPage.tsx";
import type { Entry, Tool } from "./group.ts";
import { useSteps } from "./useSteps.ts";
import {
  clockOf,
  durationOf,
  failed,
  isRunning,
  kindOf,
  type Live,
  lineWords,
  objectOf,
  resultOf,
  span,
  tense,
  thoughtMs,
  titleOf,
} from "./words.ts";

/** What a group's panel shows: its list, or one call's page; `solo` when the group had one entry as it opened. */
export interface Open {
  call: string | null;
  solo: boolean;
  /** The row the arrow keys are on; -1 before a key moved it. */
  sel: number;
}

const glyphs: Record<string, IconName> = {
  execute: "term",
  read: "doc",
  edit: "pencil",
  search: "search",
  fetch: "globe",
  computer: "cursor",
  mcp: "box",
};

const typing = (t: Tool) => /type|key/i.test(t.native);

const glyphOf = (t: Tool): IconName =>
  kindOf(t) === "computer" && typing(t) ? "kbd" : (glyphs[kindOf(t)] ?? "code");

/** The pages wide enough for code: a command and its output, a diff, a file, search results. */
export const codeKinds = new Set(["execute", "read", "edit", "search"]);

interface Facts {
  title: string;
  running: boolean;
  failed: boolean;
}

function factsOf(e: Entry, step: StepRowVm | undefined, live: Live): Facts {
  if (e.kind === "thought")
    return { title: `Thought for ${span(thoughtMs(e))}`, running: false, failed: false };
  const running = live.inTurn && isRunning(e.tool);
  const title = step?.kind === "computer" ? tense(step.label, running) : titleOf(e.tool, running);
  return { title, running, failed: failed(e.tool) || step?.status === "failed" };
}

function Row({
  entry,
  step,
  live,
  now,
  on,
  onPick,
}: {
  entry: Entry;
  step?: StepRowVm;
  live: Live;
  now: number;
  on: boolean;
  onPick: () => void;
}) {
  const f = factsOf(entry, step, live);
  const tool = entry.kind === "call" ? entry.tool : undefined;
  const sub = tool ? objectOf(tool) : entry.kind === "thought" ? entry.text : "";
  const result = tool && !f.running ? resultOf(tool) : "";
  return (
    <button
      type="button"
      className={`crow${on ? " on" : ""}${f.running ? " run" : ""}`}
      onClick={onPick}
      data-testid="call-row"
      data-kind={tool ? kindOf(tool) || "other" : "thought"}
      data-call={entry.id}
    >
      <span className="g">
        {f.running && !live.blocked ? (
          <Dots small />
        ) : f.failed ? (
          <Icon name="x" size="s" className="red" />
        ) : (
          <Icon name={tool ? glyphOf(tool) : "chat"} size="s" />
        )}
      </span>
      <span className="tx">
        <span className="t">{f.title}</span>
        {sub && sub !== f.title && <span className={tool ? "sub" : "sub w"}>{sub}</span>}
      </span>
      {f.running ? (
        <span className="m mono">{clockOf(now - entry.tsMs)}</span>
      ) : (
        <span className={`m${f.failed ? " red" : ""}${/^[+−]/.test(result) ? " mono" : ""}`}>
          {result || (f.failed ? "failed" : "")}
        </span>
      )}
      <Icon name="chevR" size="xs" className="cv" />
    </button>
  );
}

function headOf(
  entries: Entry[],
  entry: Entry | undefined,
  step: StepRowVm | undefined,
  live: Live,
  now: number,
): { title: string; sub: ReactNode } {
  if (!entry) {
    const first = entries[0]?.tsMs ?? 0;
    const last = entries.at(-1)?.tsMs ?? 0;
    const range = clock(first) === clock(last) ? clock(first) : `${clock(first)} – ${clock(last)}`;
    const line = lineWords(entries, live);
    return {
      title: lineWords(entries, { inTurn: false, blocked: false })?.words ?? "",
      sub: (
        <>
          <span className="mono">{range}</span>
          {line?.running && <span>· Running</span>}
          {line?.failed && (
            <span className="red">
              · <Icon name="x" size="xs" /> {line.failed}
            </span>
          )}
        </>
      ),
    };
  }
  const f = factsOf(entry, step, live);
  const took =
    step && step.atMs > entry.tsMs && entry.kind === "call" ? ` · ${durationOf(step.atMs - entry.tsMs)}` : "";
  if (f.running)
    return {
      title: f.title,
      sub: (
        <span>
          Running · <span className="mono">{clockOf(now - entry.tsMs)}</span>
        </span>
      ),
    };
  const exit = entry.kind === "call" && entry.tool.exitCode ? ` · exit ${entry.tool.exitCode}` : "";
  return {
    title: f.title,
    sub: (
      <>
        {f.failed && (
          <span className="red">
            <Icon name="x" size="xs" /> Failed
          </span>
        )}
        <span>
          {f.failed ? `${exit} · ` : ""}
          <span className="mono">{clock(entry.tsMs)}</span>
          {took}
        </span>
      </>
    ),
  };
}

/** A group's calls: the list on a rail, and each call's own page. Shared by the popover and the sheet. */
export function CallsPanel({
  entries,
  open,
  thread,
  live,
  onOpen,
  onLook,
  onClose,
  sheet,
}: {
  entries: Entry[];
  open: Open;
  thread: string;
  live: Live;
  onOpen: (call: string | null) => void;
  /** A computer step's row shows the screen as it was instead of a page. */
  onLook?: (step: StepRowVm) => void;
  onClose: () => void;
  sheet?: boolean;
}) {
  const { view } = useSteps(thread);
  const running = live.inTurn && entries.some((e) => e.kind === "call" && isRunning(e.tool));
  const now = useNow(running ? 1000 : 30_000);
  const steps = new Map(view.rows.filter((s) => s.call).map((s) => [s.call, s]));
  const solo = open.solo && entries.length <= 1;
  const entry = entries.find((e) => e.id === open.call);
  const head = headOf(entries, entry, entry && steps.get(entry.id), live, now);
  const pick = (e: Entry) => {
    const step = steps.get(e.id);
    if (step?.kind === "computer" && onLook) {
      onLook(step);
      onClose();
    } else onOpen(e.id);
  };
  return (
    <>
      <div className="chead">
        {entry && !solo ? (
          <button
            type="button"
            className="cbk"
            aria-label="Back"
            onClick={() => onOpen(null)}
            data-testid="calls-back"
          >
            <Icon name="chevL" size="s" />
          </button>
        ) : (
          <span />
        )}
        <div className="ctt">
          <b data-testid="calls-title">{head.title}</b>
          <small data-testid="calls-sub">{head.sub}</small>
        </div>
        {sheet ? (
          <button
            type="button"
            className="cbk"
            aria-label="Close"
            onClick={onClose}
            data-testid="calls-close"
          >
            <Icon name="x" size="s" />
          </button>
        ) : (
          <span />
        )}
      </div>
      <div className="cview" data-scroll>
        <div className="cin">
          {entry ? (
            <CallPage key={entry.id} entry={entry} step={steps.get(entry.id)} inTurn={live.inTurn} />
          ) : (
            <div className="clist" data-testid="calls-list">
              {entries.map((e, i) => (
                <Row
                  key={e.id}
                  entry={e}
                  step={steps.get(e.id)}
                  live={live}
                  now={now}
                  on={i === open.sel}
                  onPick={() => pick(e)}
                />
              ))}
            </div>
          )}
        </div>
      </div>
    </>
  );
}
