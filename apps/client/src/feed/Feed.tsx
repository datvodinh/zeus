// Chat and thread feeds: one renderer for every item kind from client-core.
import type { ContentVm, Item, OutputVm, PullVm, ThreadVm } from "@app/client";
import {
  ApprovalPointer,
  CodeBlock,
  CoordinatorMessage,
  Icon,
  QuietLine,
  ThreadChip,
  YouMessage,
} from "@app/ui";
import { Fragment, type ReactNode, useState } from "react";
import { ChangesChip, PullChip, QuoteChip } from "../components/git/index.ts";
import { OpenSignIn } from "../components/thread/OpenSignIn.tsx";
import { stateLine } from "../components/thread/stateLine.ts";
import { ThreadFace } from "../components/thread/ThreadFace.tsx";
import { useClient } from "../hooks/useClient.ts";
import { clock } from "../lib/format.ts";
import { navigate } from "../lib/router.ts";
import { toast } from "../lib/toast.ts";
import { markdown } from "./Markdown.tsx";
import { QuestionPanel } from "./QuestionPanel.tsx";
import { RelayRow } from "./Relay.tsx";
import { FeedTail } from "./Tail.tsx";
import { tagged } from "./tagged.tsx";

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

export function OutputChips({
  outputs,
  project,
  at,
}: {
  outputs: OutputVm[];
  project: string;
  at?: { pulls: PullVm[]; base: string; inThread: boolean };
}) {
  const pullOf = (o: OutputVm) =>
    o.kind === "pr" ? at?.pulls.find((p) => p.url === o.url || pullPath(p) === pathOf(o.url)) : undefined;
  // In its thread a pull request sits in the row under the last message.
  const shown = at?.inThread ? outputs.filter((o) => !pullOf(o)?.thread) : outputs;
  if (!shown.length) return null;
  return (
    <div className="chips">
      {shown.map((o) => {
        const p = pullOf(o);
        if (p && at)
          return (
            <PullChip key={o.id || o.name} repo={p.repo} number={p.number} pulls={at.pulls} base={at.base} />
          );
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

const pullPath = (p: PullVm) => `/${p.repo}/pull/${p.number}`;
const pathOf = (url: string) => url.replace(/^https?:\/\/[^/]+/, "").toLowerCase();

const noThreads: ThreadVm[] = [];
const noPulls: PullVm[] = [];

interface At {
  stream: string;
  project: string;
  thread?: ThreadVm | null;
  inThread: boolean;
  threads: ThreadVm[];
  pulls: PullVm[];
  /** The chat or thread this feed is. */
  base: string;
}

/** The thread's own pull requests and how much it changes, under its last message. */
function GitRow({ at }: { at: At }) {
  const t = at.thread;
  if (!t) return null;
  const opened = at.pulls.filter((p) => p.thread === t.id);
  if (!opened.length && !t.changes.files) return null;
  return (
    <div className="gitrow" data-testid="git-row">
      {opened.map((p) => (
        <PullChip
          key={`${p.repo}#${p.number}`}
          repo={p.repo}
          number={p.number}
          pulls={at.pulls}
          base={at.base}
        />
      ))}
      {t.changes.files > 0 && <ChangesChip thread={t.id} changes={t.changes} />}
    </div>
  );
}

export function Feed({
  items,
  stream,
  project,
  thread,
  threads = noThreads,
  pulls = noPulls,
  working = false,
}: {
  items: Item[];
  stream: string;
  project: string;
  thread?: ThreadVm | null;
  threads?: ThreadVm[];
  pulls?: PullVm[];
  /** Chat only: the coordinator is answering. */
  working?: boolean;
}) {
  const rows = group(items);
  const inThread = stream.startsWith("thread:");
  const base = inThread ? `/t/${stream.slice(7)}` : `/p/${project}`;
  const at: At = { stream, project, thread, inThread, threads, pulls, base };
  const last = rows.findLast((r) => r.type === "agent")?.id;
  return (
    <div className="chat" data-testid="feed">
      {rows.map((r) => (
        <Fragment key={r.id}>
          {renderRow(r, at)}
          {r.id === last && <GitRow at={at} />}
        </Fragment>
      ))}
      {!last && <GitRow at={at} />}
      <FeedTail items={items} thread={inThread ? thread : undefined} working={working} />
    </div>
  );
}

/** A message's first line without its Markdown marks, for a folded relay. */
function gist(text: string): string {
  const line = text.split("\n").find((l) => l.trim()) ?? "";
  return line
    .replaceAll(/\[([^\]\n]*)\]\([^)\s]*\)/g, "$1")
    .replaceAll(/[*_`#>]+/g, "")
    .trim();
}

function renderRow(r: Row, at: At): ReactNode {
  switch (r.type) {
    case "message":
      if (r.author === "human") return <YouMessage text={tagged(r.text, at)} />;
      return (
        <CoordinatorMessage
          who={
            r.author === "peer"
              ? `from ${r.authorName} (peer)`
              : r.author === "thread"
                ? r.threadTitle || r.authorName
                : r.authorName || "Coordinator"
          }
          time={clock(r.tsMs)}
          text={markdown(r.text, at)}
        >
          <OutputChips outputs={r.outputs} project={at.project} at={at} />
        </CoordinatorMessage>
      );
    case "you":
      // The coordinator's note to this thread: the receiving side of a relay.
      if (r.author === "coordinator")
        return (
          <RelayRow sent={false} thread="" title="" gist={gist(r.text)}>
            <div className="ctext">{markdown(r.text, at)}</div>
          </RelayRow>
        );
      return (
        <YouMessage
          text={tagged(r.text, at)}
          quote={r.quote.path ? <QuoteChip quote={r.quote} /> : undefined}
        />
      );
    case "agent":
      return (
        <div className="ctext" data-testid="agent-text">
          {markdown(r.text, at)}
        </div>
      );
    case "thought":
    case "tool":
      return null;
    case "tools":
      return <ToolGroup tools={r.tools} />;
    case "thread":
      return <ThreadRow t={r.thread} />;
    case "quiet":
      return <QuietLine text={r.text} />;
    case "decision":
      return <Decision d={r} stream={at.stream} />;
    case "approval":
      if (at.inThread || r.approval.status !== "pending")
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
      return <QuestionPanel q={r.question} from={at.inThread ? "thread" : "chat"} />;
    case "finished":
      return (
        <div className="col" style={{ gap: 8 }} data-testid="finished">
          {r.summary && (r.failed || !at.inThread) && <div className="ctext">{markdown(r.summary)}</div>}
          <OutputChips outputs={r.outputs} project={at.project} at={at} />
        </div>
      );
    case "output":
      return <OutputChips outputs={[r.output]} project={at.project} at={at} />;
    case "relay":
      return (
        <RelayRow sent thread={r.thread} title={r.threadTitle} gist={gist(r.text)}>
          <div className="ctext">{markdown(r.text, at)}</div>
        </RelayRow>
      );
    case "turnEnd":
      return r.reason && r.reason !== "completed" && r.reason !== "end_turn" ? (
        <QuietLine text={r.reason} />
      ) : null;
  }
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
      <div className="ctext">{markdown(d.question)}</div>
      <div className="chips">
        {d.options.map((o, i) => (
          <button
            type="button"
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
