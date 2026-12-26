import type { Item } from "@app/client";
import { QuietLine } from "@app/ui";
import { SentFiles } from "../components/files/SentFiles.tsx";
import { QuoteChip } from "../components/git/index.ts";
import { ThreadRow } from "../components/thread/ThreadRow.tsx";
import type { Post } from "../components/upload/outbox.ts";
import { useClient, useConnection } from "../hooks/useClient.ts";
import { dayTime } from "../lib/format.ts";
import { navigate } from "../lib/router.ts";
import type { MessageRef } from "./actions/actions.ts";
import { threadMenu } from "./actions/threadMenu.ts";
import type { At } from "./at.ts";
import { Steps } from "./calls/Steps.tsx";
import { markdown } from "./Markdown.tsx";
import { Brief } from "./message/Brief.tsx";
import { Decision } from "./message/Decision.tsx";
import { Made } from "./message/Made.tsx";
import { Mine } from "./message/Mine.tsx";
import { PostLine, usePostMenu } from "./message/Posted.tsx";
import { Relay } from "./message/Relay.tsx";
import { Says } from "./message/Says.tsx";
import { Speaker } from "./message/Speaker.tsx";
import { Started } from "./message/Started.tsx";
import { Outputs } from "./Outputs.tsx";
import { Answered } from "./question/Answered.tsx";
import { endWords, type FeedRow, type ThreadsRow } from "./rows.ts";
import { tagged } from "./tagged.tsx";

const ref = (at: At, id: string, text: string, mine: boolean, author: string): MessageRef => ({
  stream: at.stream,
  id,
  text,
  mine,
  author,
  project: at.project,
});

interface FeedItemProps {
  r: FeedRow;
  at: At;
  continued?: boolean;
  post?: Post;
}

export function FeedItem({ r, at, continued = false, post }: FeedItemProps) {
  switch (r.type) {
    case "time":
      return <span className="num">{dayTime(r.tsMs)}</span>;
    case "message":
      return r.author === "human" ? (
        <Yours r={r} at={at} post={post} />
      ) : (
        <Message r={r} at={at} continued={continued} />
      );
    case "you":
      if (r.author === "coordinator")
        return (
          <Brief testId="coordinator-note" textId="note-text" moreId="note-more">
            {markdown(r.text, at)}
          </Brief>
        );
      return (
        <Mine
          m={ref(at, r.id, r.text, true, "You")}
          marks={r.marks}
          text={tagged(r.text, at)}
          quote={r.quote.path ? <QuoteChip quote={r.quote} /> : undefined}
        />
      );
    case "agent":
      return (
        <Says
          m={ref(at, r.id, r.text, false, at.thread?.title ?? "")}
          marks={r.marks}
          plain
          testId="agent-text"
        >
          {markdown(r.text, at)}
        </Says>
      );
    case "calls":
      return (
        <Steps
          row={r}
          live={at.live}
          counted={at.inThread}
          open={at.open.has(r.id)}
          onToggle={() => at.toggle(r.id)}
          steps={at.steps}
          thread={at.inThread ? at.stream.slice("thread:".length) : ""}
        />
      );
    case "started":
      return <Started item={r} project={at.project} prose={(t) => markdown(t, at)} />;
    case "threads":
      return <Threads r={r} at={at} />;
    case "artifact":
      return <Made project={at.project} artifacts={[r.artifact]} />;
    case "quiet":
      return <QuietLine text={r.text} />;
    case "turnEnd":
      return <QuietLine text={endWords(r.reason)} />;
    case "decision":
      return <Decision d={r} stream={at.stream} />;
    case "approval":
      return (
        <button
          type="button"
          className="quietline"
          onClick={() => navigate(`/inbox/${encodeURIComponent(r.approval.id)}`)}
          data-testid="waits-in-inbox"
        >
          {r.approval.action === "peer_message"
            ? "A message waits for you in the Inbox"
            : "Waits for you in the Inbox"}
        </button>
      );
    case "question":
      return (
        <Answered
          q={r.question}
          from={at.inThread ? "thread" : "chat"}
          thread={at.threads.find((t) => t.id === r.question.thread)}
        />
      );
    case "finished":
      return (
        <div className="turn" data-testid="finished">
          {r.summary && (r.failed || !at.inThread) && (
            <div className={at.inThread ? "plainsay" : "card says voice"}>{markdown(r.summary, at)}</div>
          )}
          <Outputs outputs={r.outputs} at={at} />
        </div>
      );
    case "output":
      return <Outputs outputs={[r.output]} at={at} />;
    case "relay":
      return (
        <Relay thread={r.thread} title={r.threadTitle} flush={at.inThread}>
          {markdown(r.text, at)}
        </Relay>
      );
    case "thought":
    case "tool":
      return null;
  }
}

type Said = Extract<Item, { type: "message" }>;

function Yours({ r, at, post }: { r: Said; at: At; post?: Post }) {
  const menu = usePostMenu(post, at.onEdit);
  const offline = useConnection() !== "open";
  return (
    <>
      <SentFiles project={at.project} files={r.files} dim={!!post} />
      {(r.text || !r.files.length) && (
        <Mine
          m={ref(at, r.id, r.text, true, "You")}
          marks={r.marks}
          text={tagged(r.text, at)}
          waiting={offline && !!post && post.state !== "failed"}
          menu={menu}
        />
      )}
      {post && <PostLine p={post} />}
    </>
  );
}

function Message({ r, at, continued }: { r: Said; at: At; continued: boolean }) {
  const thread = r.author === "thread";
  const author = thread ? r.threadTitle : r.author === "peer" ? r.authorName : "";
  const speaker = thread
    ? !at.inThread && !continued && <Speaker thread={r.thread} title={r.threadTitle || "Thread"} />
    : r.author === "peer" && <Speaker thread="" title={`From ${r.authorName}`} />;
  return (
    <>
      {r.text && (
        <Says
          m={ref(at, r.id, r.text, false, author)}
          marks={r.marks}
          speaker={speaker}
          testId={thread ? "thread-post" : "coordinator-message"}
        >
          {markdown(r.text, at)}
        </Says>
      )}
      <Outputs outputs={r.outputs} at={at} />
      <Made project={at.project} files={r.files} artifacts={r.artifacts} />
    </>
  );
}

function Threads({ r, at }: { r: ThreadsRow; at: At }) {
  const c = useClient();
  return (
    <div className="card group">
      {r.threads.map((t) => (
        <ThreadRow
          key={t.id}
          t={t}
          asked={at.asking.has(t.id)}
          menu={() => threadMenu(c, t.id, t)}
          testId="thread-chip"
        />
      ))}
    </div>
  );
}
