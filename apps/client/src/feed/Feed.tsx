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
import { Fragment, type ReactNode, useState } from "react";
import { OpenSignIn } from "../components/thread/OpenSignIn.tsx";
import { stateLine } from "../components/thread/stateLine.ts";
import { ThreadFace } from "../components/thread/ThreadFace.tsx";
import { useClient } from "../hooks/useClient.ts";
import { clock } from "../lib/format.ts";
import { navigate } from "../lib/router.ts";
import { toast } from "../lib/toast.ts";
import { QuestionPanel } from "./QuestionPanel.tsx";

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
  threads = [],
}: {
  items: Item[];
  stream: string;
  project: string;
  inThread?: boolean;
  threads?: ThreadVm[];
}) {
  const rows = group(items);
  let lastWho = "";
  return (
    <div className="chat" data-testid="feed">
      {rows.map((r) => {
        const who = r.type === "message" && r.author !== "human" ? r.authorName || "Coordinator" : "";
        const head = r.type === "message";
        lastWho = who || (r.type === "thread" || r.type === "quiet" ? lastWho : "");
        return (
          <Fragment key={r.id}>
            {renderRow(r, { stream, project, inThread: !!inThread, head, threads })}
          </Fragment>
        );
      })}
    </div>
  );
}

function renderRow(
  r: Row,
  ctx: { stream: string; project: string; inThread: boolean; head: boolean; threads: ThreadVm[] },
): ReactNode {
  switch (r.type) {
    case "message":
      if (r.author === "human") return <YouMessage text={r.text} />;
      return (
        <CoordinatorMessage
          who={
            r.author === "peer"
              ? `from ${r.authorName} (peer)`
              : r.author === "thread"
                ? r.threadTitle || r.authorName
                : r.authorName || "Coordinator"
          }
          time={ctx.head ? clock(r.tsMs) : ""}
          text={tagged(r.text, ctx.threads)}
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
      return <QuestionPanel q={r.question} from={ctx.inThread ? "thread" : "chat"} />;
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
      return r.reason && r.reason !== "completed" && r.reason !== "end_turn" ? (
        <QuietLine text={r.reason} />
      ) : null;
  }
}

const threadLink = /\[([^\]\n]*)\]\(thread:([A-Za-z0-9_-]+)\)/g;

/** The coordinator names threads inline as [title](thread:<id>): each becomes a live tag with the thread's state. */
export function tagged(text: string, threads: ThreadVm[]): ReactNode {
  if (!text.includes("](thread:")) return text;
  const out: ReactNode[] = [];
  let at = 0;
  for (const m of text.matchAll(threadLink)) {
    const [whole, title, id] = m;
    const i = m.index ?? 0;
    if (i > at) out.push(text.slice(at, i));
    const t = threads.find((x) => x.id === id);
    const needs = t?.state === "needs_you";
    out.push(
      <button
        type="button"
        key={`${id}:${i}`}
        className={`ttag${needs ? " needs" : ""}`}
        onClick={() => navigate(`/t/${id}`)}
        data-testid="thread-tag"
      >
        {t?.state === "done" ? <Icon name="check" size="xs" /> : <span className="dot" />}
        {t?.title || title}
      </button>,
    );
    at = i + whole.length;
  }
  if (at < text.length) out.push(text.slice(at));
  return out;
}

function ThreadRow({ t }: { t: ThreadVm }) {
  const inv = t.state === "needs_you";
  const chip = (
    <ThreadChip
      title={t.title}
      status={stateLine(t)}
      inverted={inv}
      screen={!inv && <ThreadFace thread={t} />}
      onClick={() => navigate(`/t/${t.id}`)}
    />
  );
  if (!(inv && t.signIn)) return chip;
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

function ToolGroup({ tools }: { tools: Tool[] }) {
  const [open, setOpen] = useState(false);
  const cmds = tools.filter(isCmd).length;
  const first = tools[0];
  if (!first) return null;
  const label =
    tools.length === 1 ? (
      isCmd(first) ? (
        <span className="mono">{toolTitle(first)}</span>
      ) : (
        toolTitle(first)
      )
    ) : cmds === tools.length ? (
      `Ran ${tools.length} commands`
    ) : (
      `Used ${tools.length} tools`
    );
  const last = tools.at(-1) ?? first;
  const res = toolResult(last);
  return (
    <>
      <button
        type="button"
        className="tool"
        onClick={() => setOpen(!open)}
        style={{ width: "100%", textAlign: "left", fontSize: 13 }}
        aria-expanded={open}
        data-testid="tool"
      >
        <span
          style={{ flex: 1, minWidth: 0, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}
        >
          {label}
        </span>
        {tools.length > 1 && <span className="mono t-c1 l2">{toolTitle(last).slice(0, 40)}</span>}
        {res && <span className={`t-c1 ${/failed|exit/.test(res) ? "red" : "l2"}`}>{res}</span>}
        <Icon name={open ? "chevD" : "chevR"} size="xs" />
      </button>
      {open && tools.map((t) => <ToolBody key={t.id} t={t} several={tools.length > 1} />)}
    </>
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
