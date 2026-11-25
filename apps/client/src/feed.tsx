// Chat and thread feeds: one renderer for every item kind from client-core.
import type { ContentVm, Item, OutputVm, ThreadVm } from "@app/client";
import {
  ApprovalPointer,
  BriefPin,
  CodeBlock,
  CoordinatorMessage,
  Icon,
  QuietLine,
  ThreadChip,
  YouMessage,
} from "@app/ui";
import { Fragment, type ReactNode, useEffect, useState } from "react";
import { OpenSignIn, stateLine, ThreadFace } from "./kit.tsx";
import { clock, navigate, toast, useClient } from "./lib.tsx";

type Tool = Extract<Item, { type: "tool" }>;
type Row = Item | { type: "tools"; id: string; tsMs: number; tools: Tool[] };

/** Consecutive tool calls fold into one collapsed row. */
/** Agent bookkeeping tools (checklist, outputs, coordinator messages, screen steps) show elsewhere, not as tool rows. */
const hidden = (t: Tool) => t.native.startsWith("mcp__agent__");

function group(items: Item[]): Row[] {
  const out: Row[] = [];
  for (const it of items) {
    if (it.type === "tool" && hidden(it)) continue;
    const last = out.at(-1);
    if (it.type === "tool") {
      if (last?.type === "tools") last.tools.push(it);
      else out.push({ type: "tools", id: `tools:${it.id}`, tsMs: it.tsMs, tools: [it] });
    } else out.push(it);
  }
  return out;
}

export function outputHref(o: OutputVm, project: string): string {
  const m = /^schedule:([^:]+):(.+)$/.exec(o.url);
  if (m) return `/p/${project}/schedules/${m[1]}/runs/${m[2]}`;
  return o.url;
}

export function OutputChips({ outputs, project }: { outputs: OutputVm[]; project: string }) {
  if (!outputs.length) return null;
  return (
    <div className="chips">
      {outputs.map((o) => {
        const href = outputHref(o, project);
        const internal = href.startsWith("/p/");
        if (!href)
          return (
            <span key={o.id || o.name} className="chip" data-testid="output-chip">
              {o.name}
            </span>
          );
        return (
          <a
            key={o.id || o.name}
            className="chip"
            href={href}
            target={internal ? undefined : "_blank"}
            rel="noreferrer"
            onClick={(e) => {
              if (!internal) return;
              e.preventDefault();
              navigate(href);
            }}
            data-testid="output-chip"
          >
            {o.name}
          </a>
        );
      })}
    </div>
  );
}

export function Feed({
  items,
  stream,
  project,
  inThread,
}: {
  items: Item[];
  stream: string;
  project: string;
  inThread?: boolean;
}) {
  const rows = group(items);
  let lastWho = "";
  // Each turn starts at the first item after the previous turn's end; DoneLine shows how long the whole turn took.
  let turnStart = 0;
  return (
    <div className="chat" data-testid="feed">
      {rows.map((r) => {
        const who = r.type === "message" && r.author !== "human" ? r.authorName || "Coordinator" : "";
        const head = r.type === "message";
        lastWho = who || (r.type === "thread" || r.type === "quiet" ? lastWho : "");
        if (!turnStart) turnStart = r.tsMs;
        const started = turnStart;
        if (r.type === "turnEnd") turnStart = 0;
        return (
          <Fragment key={r.id}>
            {renderRow(r, { stream, project, inThread: !!inThread, head, started })}
          </Fragment>
        );
      })}
    </div>
  );
}

function renderRow(
  r: Row,
  ctx: { stream: string; project: string; inThread: boolean; head: boolean; started: number },
): ReactNode {
  switch (r.type) {
    case "message":
      if (r.author === "human") return <YouMessage text={r.text} />;
      return (
        <CoordinatorMessage
          who={r.author === "peer" ? `from ${r.authorName} (peer)` : r.authorName || "Coordinator"}
          time={ctx.head ? clock(r.tsMs) : ""}
          text={r.text}
        >
          <OutputChips outputs={r.outputs} project={ctx.project} />
        </CoordinatorMessage>
      );
    case "you":
      return <YouMessage text={r.text} />;
    case "agent":
      return (
        <div className="ctext" data-testid="agent-text">
          {r.text}
        </div>
      );
    case "thought":
      return null;
    case "tools":
      return <ToolGroup tools={r.tools} />;
    case "thread":
      return <ThreadRow t={r.thread} />;
    case "quiet":
      return <QuietLine text={r.text} />;
    case "decision":
      return <Decision d={r} stream={ctx.stream} />;
    case "approval":
      if (ctx.inThread || r.approval.status !== "pending")
        return (
          <ApprovalPointer
            action={r.approval.action}
            thread=""
            status={r.approval.status}
            onClick={() => navigate(`/inbox/${r.approval.id}`)}
          />
        );
      return (
        <button
          type="button"
          className="tc inv"
          style={{ width: "100%", textAlign: "left" }}
          onClick={() => navigate(`/inbox/${r.approval.id}`)}
          data-testid="approval-pointer"
        >
          <span className="tx">
            <b>{r.approval.action}</b>
            <small>
              {r.approval.threadTitle}
              {r.approval.env === "prod" ? " · production" : ""}
            </small>
          </span>
          <Icon name="chevR" size="xs" />
        </button>
      );
    case "question":
      return (
        <div className="col" style={{ gap: 8 }} data-testid="question">
          <div className="ctext">{r.text}</div>
          {!ctx.inThread && r.thread && (
            <div className="chips">
              <button type="button" className="chip" onClick={() => navigate(`/t/${r.thread}`)}>
                Answer
              </button>
            </div>
          )}
        </div>
      );
    case "finished":
      return (
        <div className="col" style={{ gap: 8 }} data-testid="finished">
          {r.summary && (r.failed || !ctx.inThread) && <div className="ctext">{r.summary}</div>}
          <OutputChips outputs={r.outputs} project={ctx.project} />
        </div>
      );
    case "output":
      return <OutputChips outputs={[r.output]} project={ctx.project} />;
    case "brief":
      return (
        <div className="col" style={{ gap: 8 }}>
          <BriefPin
            title={r.text || "Morning brief"}
            items={r.items.map((i) => ({ label: i.text, state: i.state }))}
          />
        </div>
      );
    case "turnEnd":
      if (r.reason && r.reason !== "completed" && r.reason !== "end_turn")
        return <QuietLine text={r.reason} />;
      // DoneLine (activity spec §2): the whole turn's time, centered in l3 with a check.
      return ctx.inThread ? (
        <p className="qline" data-testid="done-line">
          <Icon name="check" />
          Done in {took(r.tsMs - ctx.started)}
        </p>
      ) : null;
  }
}

function ThreadRow({ t }: { t: ThreadVm }) {
  // Only the approval pointer is white; the thread card stays gray with its status glyph (activity spec rule 3).
  const chip = (
    <ThreadChip
      title={t.title}
      state={t.state}
      active={t.active}
      status={stateLine(t)}
      screen={<ThreadFace thread={t} />}
      onClick={() => navigate(`/t/${t.id}`)}
    />
  );
  if (!(t.state === "needs_you" && t.signIn)) return chip;
  return (
    <div className="col" style={{ gap: 8 }}>
      {chip}
      <div className="chips">
        <OpenSignIn t={t} />
      </div>
    </div>
  );
}

function Decision({ d, stream }: { d: Extract<Item, { type: "decision" }>; stream: string }) {
  const c = useClient();
  const answered = d.chosen >= 0;
  return (
    <div className="col" style={{ gap: 8 }} data-testid="decision">
      <div className="ctext">{d.question}</div>
      <div className="chips">
        {d.options.map((o, i) => (
          <button
            type="button"
            // biome-ignore lint/suspicious/noArrayIndexKey: options are positional
            key={i}
            className={`chip ${(answered ? d.chosen === i : d.recommended === i) ? "pri" : ""}`}
            disabled={answered}
            style={answered && d.chosen !== i ? { opacity: 0.4 } : undefined}
            onClick={() =>
              void c
                .request("decisionAnswer", { stream, id: d.id, chosen: i })
                .catch((e: Error) => toast(e.message))
            }
          >
            {o}
          </button>
        ))}
      </div>
    </div>
  );
}

const isCmd = (t: Tool) => t.category === "execute" || t.native === "Bash" || t.native === "shell";

function toolTitle(t: Tool): string {
  if (isCmd(t)) {
    try {
      const inp = JSON.parse(t.input || "{}") as { command?: string };
      if (inp.command) return inp.command;
    } catch {}
  }
  return t.title || t.native;
}

function diffStat(c: ContentVm): string {
  let a = 0;
  let d = 0;
  for (const l of c.diff.split("\n")) {
    if (l.startsWith("+") && !l.startsWith("+++")) a++;
    else if (l.startsWith("-") && !l.startsWith("---")) d++;
  }
  return `+${a} −${d}`;
}

function toolResult(t: Tool): string {
  if (t.status === "pending" || t.status === "in_progress") return "Running";
  const diff = t.content.find((c) => c.type === "diff");
  if (diff) return diffStat(diff);
  if (isCmd(t)) {
    const out = t.output || t.content.map((c) => c.text).join("\n");
    const m = /(\d+) (failed|passed)/.exec(out);
    if (m) return `${m[1]} ${m[2]}`;
    return t.exitCode ? `exit ${t.exitCode}` : t.status === "failed" ? "failed" : "";
  }
  return t.status === "failed" ? "failed" : "";
}

// Verbs per ToolInfo.category (activity spec §2): present while running, past once done, and the summary noun.
const verbs: Record<string, [string, string, string]> = {
  read: ["Reading", "Read", "file"],
  edit: ["Editing", "Edited", "file"],
  execute: ["Running", "Ran", "command"],
  search: ["Searching", "Searched", "search"],
  fetch: ["Fetching", "Fetched", "page"],
  mcp: ["Using", "Used", "tool"],
  computer: ["Clicking", "Clicked", "action"],
  other: ["Working", "Did", "step"],
};

function category(t: Tool): string {
  if (isCmd(t)) return "execute";
  if (t.category in verbs) return t.category;
  if (/^(Write|Edit|MultiEdit)$/.test(t.native)) return "edit";
  if (/^(Read)$/.test(t.native)) return "read";
  if (/^(Grep|Glob)$/.test(t.native)) return "search";
  if (t.native.startsWith("mcp__")) return "mcp";
  return "other";
}

const running = (t: Tool) => t.status === "pending" || t.status === "in_progress";

/** "Ran 2 commands, edited 1 file": counts in order of first appearance. */
function summary(tools: Tool[]): string {
  const counts = new Map<string, number>();
  for (const t of tools) counts.set(category(t), (counts.get(category(t)) ?? 0) + 1);
  const parts = [...counts].map(([c, n], i) => {
    const [, past, noun] = verbs[c] ?? ["", "Did", "step"];
    const verb = i === 0 ? past : past.toLowerCase();
    return `${verb} ${n} ${noun}${n === 1 ? "" : noun === "search" ? "es" : "s"}`;
  });
  return parts.join(", ");
}

/** The object of a call: the command, or the path or title. */
function toolObject(t: Tool): string {
  if (isCmd(t)) return toolTitle(t);
  try {
    const inp = JSON.parse(t.input || "{}") as {
      file_path?: string;
      path?: string;
      pattern?: string;
      url?: string;
    };
    const o = inp.file_path ?? inp.path ?? inp.pattern ?? inp.url;
    if (o) return o;
  } catch {}
  return toolTitle(t);
}

/**
 * ToolGroup (activity spec §2): consecutive calls under one header ("Ran 2 commands, edited 1 file"). A single
 * call is just its row. The group is open while a call runs and closes 600 ms after the last one ends; a click on
 * the header toggles it, and a click on a row opens that call's output or diff.
 */
function ToolGroup({ tools }: { tools: Tool[] }) {
  const busy = tools.some(running);
  const [open, setOpen] = useState(busy);
  const [touched, setTouched] = useState(false);
  useEffect(() => {
    if (touched) return;
    if (busy) {
      setOpen(true);
      return;
    }
    const t = setTimeout(() => setOpen(false), 600);
    return () => clearTimeout(t);
  }, [busy, touched]);
  const first = tools[0];
  if (!first) return null;
  if (tools.length === 1)
    return (
      <div className="ag">
        <ToolRow t={first} testId="tool" />
      </div>
    );
  const failed = tools.filter((t) => t.status === "failed" || (t.exitCode ?? 0) !== 0).length;
  return (
    <div className="ag">
      <button
        type="button"
        className="h"
        onClick={() => {
          setTouched(true);
          setOpen(!open);
        }}
        style={{ width: "100%", textAlign: "left" }}
        aria-expanded={open}
        data-testid="tool"
      >
        <span className={busy ? "shim" : undefined}>{summary(tools)}</span>
        <span className="m">
          {failed > 0 ? <span className="red">{failed} failed</span> : toolResult(tools.at(-1) ?? first)}
        </span>
        <Icon name={open ? "chevD" : "chevR"} />
      </button>
      {open && tools.map((t) => <ToolRow key={t.id} t={t} testId="tool-row" />)}
    </div>
  );
}

/** ToolRow: glyph, verb, mono object, result. Running commands show a fixed output peek; a click opens the call. */
function ToolRow({ t, testId }: { t: Tool; testId: string }) {
  const [open, setOpen] = useState(false);
  const [present, past] = verbs[category(t)] ?? ["Working", "Did"];
  const run = running(t);
  const bad = t.status === "failed" || (t.exitCode ?? 0) !== 0;
  const res = run ? "" : toolResult(t);
  const out = (t.output || t.content.map((c) => c.text).join("\n")).trimEnd().split("\n").slice(-3);
  return (
    <div className="ar">
      <button
        type="button"
        className="ln1"
        onClick={() => setOpen(!open)}
        style={{ width: "100%", textAlign: "left" }}
        aria-expanded={open}
        data-testid={testId}
      >
        <span className={`g ${bad ? "x" : ""}`}>
          {run ? <span className="arc sm" /> : <Icon name={bad ? "x" : "check"} />}
        </span>
        <span className={`v ${run ? "shim" : ""}`}>{run ? present : past}</span>
        <span className="o">{toolObject(t)}</span>
        {res && <span className={`r ${bad ? "red" : ""}`}>{res}</span>}
      </button>
      {run && isCmd(t) && out.some((l) => l) && (
        <div className="pk" data-testid="output-peek">
          {out.map((l, i) => (i === out.length - 1 ? <b key={i}>{l}</b> : <span key={i}>{l}</span>))}
        </div>
      )}
      {open && (
        <div style={{ padding: "0 10px 10px 34px" }}>
          <ToolBody t={t} several={false} />
        </div>
      )}
    </div>
  );
}

function ToolBody({ t, several }: { t: Tool; several: boolean }) {
  const diffs = t.content.filter((c) => c.type === "diff");
  const text = diffs.length
    ? ""
    : t.output ||
      t.content
        .filter((c) => c.type !== "diff")
        .map((c) => c.text)
        .join("\n");
  return (
    <div className="col" style={{ gap: 8 }} data-testid="tool-body">
      {several && (
        <div className="tool" style={{ fontSize: 13 }}>
          <span className={isCmd(t) ? "mono" : ""} style={{ flex: 1 }}>
            {toolTitle(t)}
          </span>
          <span className="t-c1 l2">{toolResult(t)}</span>
        </div>
      )}
      {diffs.map((d) => (
        <CodeBlock
          key={d.path}
          header={
            <>
              {d.path}
              <span className="sp" />
              {diffStat(d)}
            </>
          }
          lines={d.diff
            .split("\n")
            .filter((l) => !l.startsWith("+++") && !l.startsWith("---") && !l.startsWith("@@"))
            .map((l) => ({
              text: l.slice(1) ? ` ${l.slice(1)}` : "",
              kind: l.startsWith("+") ? "add" : l.startsWith("-") ? "del" : "plain",
            }))}
        />
      ))}
      {text.trim() && (
        <CodeBlock
          lines={text
            .trimEnd()
            .split("\n")
            .slice(-200)
            .map((l) => ({ text: l }))}
        />
      )}
    </div>
  );
}

/** "6m 12s", "48s". */
function took(ms: number): string {
  const s = Math.max(1, Math.round(ms / 1000));
  return s < 60 ? `${s}s` : `${Math.floor(s / 60)}m ${s % 60}s`;
}
