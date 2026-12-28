import type { Item } from "@app/client";
import { QuietLine } from "@app/ui";
import { SentFiles } from "../components/files/SentFiles.tsx";
import { QuoteChip } from "../components/git/index.ts";
import type { Post } from "../components/upload/outbox.ts";
import { useConnection } from "../hooks/useClient.ts";
import { dayTime } from "../lib/format.ts";
import { navigate } from "../lib/router.ts";
import { Attached } from "./Attached.tsx";
import type { MessageRef } from "./actions/actions.ts";
import { DeletedLine } from "./actions/Marks.tsx";
import type { At } from "./at.ts";
import { Steps } from "./calls/Steps.tsx";
import { markdown } from "./Markdown.tsx";
import { Brief } from "./message/Brief.tsx";
import { Decision } from "./message/Decision.tsx";
import { Hung } from "./message/Hung.tsx";
import { Mine } from "./message/Mine.tsx";
import { PostLine, usePostMenu } from "./message/Posted.tsx";
import { Relay } from "./message/Relay.tsx";
import { Says } from "./message/Says.tsx";
import { Speaker } from "./message/Speaker.tsx";
import { Started } from "./message/Started.tsx";
import { Answered } from "./question/Answered.tsx";
import { endWords, type FeedRow } from "./rows.ts";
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
  /** It goes unless you take that back. */
  deleted?: boolean;
}

export function FeedItem({ r, at, continued = false, post, deleted }: FeedItemProps) {
  if (r.type === "lines") return <Hung at={at} lines={r.lines} />;
  if (r.type === "message" && r.author === "coordinator")
    return (
      <Hung at={at} lines={r.lines} words={r.id}>
        {deleted ? <DeletedLine id={r.id} theirs /> : <Message r={r} at={at} />}
      </Hung>
    );
  if (deleted) return <DeletedLine id={r.id} theirs={!isYours(r)} />;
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
          opened={at.opened}
          steps={at.steps}
          thread={at.inThread ? at.stream.slice("thread:".length) : ""}
        />
      );
    case "started":
      return <Started item={r} project={at.project} prose={(t) => markdown(t, at)} />;
    case "artifact":
      return <Attached at={at} artifacts={[r.artifact]} />;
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
            ? "A message needs you, in the Inbox"
            : "Needs you, in the Inbox"}
        </button>
      );
    case "question":
      return (
        <Answered
          q={r.question}
          from={at.inThread ? "thread" : "chat"}
          speaker={
            r.question.from !== "coordinator" && (
              <Speaker at={at} thread={r.question.thread} title={r.question.threadTitle} />
            )
          }
        />
      );
    case "finished":
      return (
        <div className="turn" data-testid="finished">
          {r.summary && (r.failed || !at.inThread) && (
            <div className={at.inThread ? "plainsay" : "card says voice"}>{markdown(r.summary, at)}</div>
          )}
          <Attached at={at} outputs={r.outputs} />
        </div>
      );
    case "output":
      return <Attached at={at} outputs={[r.output]} />;
    case "relay":
      return <Relay>{markdown(r.text, at)}</Relay>;
    case "thought":
    case "tool":
      return null;
  }
}

const isYours = (r: FeedRow) => r.type === "you" || (r.type === "message" && r.author === "human");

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

function Message({ r, at, continued }: { r: Said; at: At; continued?: boolean }) {
  const thread = r.author === "thread";
  const author = thread ? r.threadTitle : r.author === "peer" ? r.authorName : "";
  return (
    <>
      {thread && !at.inThread && !continued && <Speaker at={at} thread={r.thread} title={r.threadTitle} />}
      {r.author === "peer" && <Speaker at={at} thread="" title={`From ${r.authorName}`} />}
      {r.text && (
        <Says
          m={ref(at, r.id, r.text, false, author)}
          marks={r.marks}
          testId={thread ? "thread-post" : "coordinator-message"}
        >
          {markdown(r.text, at)}
        </Says>
      )}
      <Attached at={at} outputs={r.outputs} files={r.files} artifacts={r.artifacts} />
    </>
  );
}
