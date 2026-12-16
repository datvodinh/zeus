// Chat and thread feeds: one renderer for every item kind from client-core.
import type { Item, OutputVm, PullVm, StepRowVm, ThreadVm } from "@app/client";
import { QuietLine } from "@app/ui";
import { Fragment, type ReactNode } from "react";
import { ArtifactCard } from "../components/artifacts/index.ts";
import { FileChips, SentFiles } from "../components/files/SentFiles.tsx";
import { ChangesChip, PullChip, QuoteChip } from "../components/git/index.ts";
import { OpenSignIn } from "../components/thread/OpenSignIn.tsx";
import { useClient } from "../hooks/useClient.ts";
import { age, clock } from "../lib/format.ts";
import { navigate } from "../lib/router.ts";
import { toast } from "../lib/toast.ts";
import { type MessageRef, useActions } from "./actions/actions.ts";
import { HeldText, HeldYou } from "./actions/Held.tsx";
import { DeletedLine } from "./actions/Marks.tsx";
import { Connector, ThreadLine } from "./Connector.tsx";
import { CallsLine } from "./calls/CallsLine.tsx";
import { fold, type Row } from "./calls/group.ts";
import { hungLines } from "./hung.ts";
import { markdown } from "./Markdown.tsx";
import { QuestionPanel } from "./QuestionPanel.tsx";
import { RelayRow } from "./Relay.tsx";
import { GrayBubble, Started } from "./Started.tsx";
import { FeedTail } from "./Tail.tsx";
import { tagged } from "./tagged.tsx";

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
  /** Threads with an open question in this feed. */
  asking: Set<string>;
  /** Messages you deleted here, in their five seconds of Undo. */
  deleting: ReadonlySet<string>;
  /** A thread only: shows a computer step's screen as it was. */
  onLook?: (step: StepRowVm) => void;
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
  onLook,
}: {
  items: Item[];
  stream: string;
  project: string;
  thread?: ThreadVm | null;
  threads?: ThreadVm[];
  pulls?: PullVm[];
  /** Chat only: the coordinator is answering. */
  working?: boolean;
  onLook?: (step: StepRowVm) => void;
}) {
  const { deleting, deleted } = useActions();
  // A deleted message leaves the feed, except while its Undo is offered.
  const inThread = stream.startsWith("thread:");
  const rows = fold(items, inThread).filter(
    (r) => !deleted.has(r.id) && !(marksOf(r)?.deleted && !deleting.has(r.id)),
  );
  const base = inThread ? `/t/${stream.slice(7)}` : `/p/${project}`;
  const last = rows.findLast((r) => r.type === "agent")?.id;
  // A thread whose open question is in the feed has that question's connector: no second line for it.
  const asking = new Set(
    items.flatMap((i) => (i.type === "question" && i.question.state === "open" ? [i.question.thread] : [])),
  );
  const at: At = { stream, project, thread, inThread, threads, pulls, base, asking, deleting, onLook };
  const hung = inThread ? new Set<string>() : hungLines(rows, asking);
  return (
    <div className="chat" data-testid="feed">
      {rows.map((r, i) => (
        <Fragment key={r.id}>
          {renderRow(r, at, sameThread(rows[i - 1], r), hung.has(r.id))}
          {r.id === last && <GitRow at={at} />}
        </Fragment>
      ))}
      {!last && <GitRow at={at} />}
      <FeedTail items={items} thread={inThread ? thread : undefined} working={working} />
    </div>
  );
}

/** A thread's post right under another from the same thread: no connector of its own. */
function sameThread(prev: Row | undefined, r: Row): boolean {
  return (
    prev?.type === "message" &&
    r.type === "message" &&
    prev.author === "thread" &&
    r.author === "thread" &&
    prev.thread === r.thread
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

const marksOf = (r: Row) =>
  r.type === "message" || r.type === "you" || r.type === "agent" ? r.marks : undefined;

const ref = (at: At, id: string, text: string, mine: boolean, author: string): MessageRef => ({
  stream: at.stream,
  id,
  text,
  mine,
  author,
  project: at.project,
});

function renderRow(r: Row, at: At, continued: boolean, hung: boolean): ReactNode {
  if (at.deleting.has(r.id))
    return (
      <DeletedLine id={r.id} leading={!(r.type === "message" && r.author === "human") && r.type !== "you"} />
    );
  switch (r.type) {
    case "message":
      if (r.author === "human")
        return (
          <>
            <SentFiles project={at.project} files={r.files} />
            {(r.text || !r.files.length) && (
              <HeldYou m={ref(at, r.id, r.text, true, "You")} marks={r.marks} text={tagged(r.text, at)} />
            )}
          </>
        );
      // The coordinator's words are its gray bubble; a peer's say who; a thread's post hangs under its connector.
      return (
        <div className="col post" data-testid={r.author === "thread" ? "thread-post" : "coordinator-message"}>
          {r.author === "peer" && (
            <div className="who">
              <b>from {r.authorName} (peer)</b> {clock(r.tsMs)}
            </div>
          )}
          {r.author === "thread" && !at.inThread && !continued && (
            <Connector
              thread={r.thread}
              title={r.threadTitle || "Thread"}
              meta={clock(r.tsMs)}
              t={at.threads.find((x) => x.id === r.thread)}
            />
          )}
          {r.text && (
            <HeldText
              m={ref(
                at,
                r.id,
                r.text,
                false,
                r.author === "thread" ? r.threadTitle : r.author === "peer" ? r.authorName : "",
              )}
              marks={r.marks}
              bubble={r.author === "coordinator"}
            >
              {markdown(r.text, at)}
            </HeldText>
          )}
          <OutputChips outputs={r.outputs} project={at.project} at={at} />
          <FileChips project={at.project} files={r.files} />
          {r.artifacts.map((a) => (
            <ArtifactCard key={a.name} project={at.project} a={a} />
          ))}
        </div>
      );
    case "artifact":
      return at.inThread ? <ArtifactCard project={at.project} a={r.artifact} /> : null;
    case "you":
      // The coordinator's note to this thread, where it arrived.
      if (r.author === "coordinator")
        return (
          <GrayBubble label="Coordinator" testId="coordinator-note">
            {markdown(r.text, at)}
          </GrayBubble>
        );
      return (
        <HeldYou
          m={ref(at, r.id, r.text, true, "You")}
          marks={r.marks}
          text={tagged(r.text, at)}
          quote={r.quote.path ? <QuoteChip quote={r.quote} /> : undefined}
        />
      );
    case "agent":
      return (
        <div className="col post">
          <HeldText
            m={ref(at, r.id, r.text, false, at.thread?.title ?? "")}
            marks={r.marks}
            testId="agent-text"
          >
            {markdown(r.text, at)}
          </HeldText>
        </div>
      );
    case "thought":
    case "tool":
      return null;
    case "calls":
      return at.inThread ? (
        <CallsLine
          row={r}
          at={{
            thread: at.stream.slice(7),
            live: {
              inTurn: !!at.thread?.active && at.thread.state === "working",
              blocked: at.thread?.state === "needs_you",
            },
            onLook: at.onLook,
          }}
        />
      ) : null;
    case "started":
      return at.inThread ? <Started item={r} project={at.project} prose={(t) => markdown(t, at)} /> : null;
    case "thread":
      return at.inThread || at.asking.has(r.thread.id) ? null : <ThreadRow t={r.thread} hung={hung} />;
    case "quiet":
      return <QuietLine text={r.text} />;
    case "decision":
      return <Decision d={r} stream={at.stream} />;
    case "approval":
      // What waits for you is answered in the Inbox; the feed only says so.
      return r.approval.status === "pending" ? (
        <QuietLine
          text={
            r.approval.action === "peer_message"
              ? "A message waits for you in the Inbox"
              : "Waiting in the Inbox"
          }
        />
      ) : null;
    case "question":
      return (
        <div className="col qwrap">
          {r.question.from !== "coordinator" && !at.inThread && (
            <Connector
              thread={r.question.thread}
              title={r.question.threadTitle || "Thread"}
              meta={
                r.question.state === "open"
                  ? r.question.items.length > 1
                    ? `${r.question.items.length} questions`
                    : age(r.tsMs)
                  : clock(r.tsMs)
              }
              asking={r.question.state === "open"}
              testId="thread-chip"
              t={at.threads.find((x) => x.id === r.question.thread)}
            />
          )}
          <QuestionPanel q={r.question} from={at.inThread ? "thread" : "chat"} />
        </div>
      );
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
        <RelayRow thread={r.thread} title={r.threadTitle} gist={gist(r.text)}>
          <div className="ctext">{markdown(r.text, at)}</div>
        </RelayRow>
      );
    case "turnEnd":
      return r.reason && r.reason !== "completed" && r.reason !== "end_turn" ? (
        <QuietLine text={r.reason} />
      ) : null;
  }
}

function ThreadRow({ t, hung }: { t: ThreadVm; hung: boolean }) {
  if (!(t.state === "needs_you" && t.signIn)) return <ThreadLine t={t} hung={hung} />;
  return (
    <div className="col" style={{ gap: 8 }}>
      <ThreadLine t={t} hung={hung} />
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
