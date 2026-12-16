import type { ArtifactCommentVm } from "@app/client";
import { Icon, type IconName } from "@app/ui";
import { useState } from "react";
import { useAuth } from "../../hooks/useAuth.ts";
import { useClient } from "../../hooks/useClient.ts";
import { mark } from "../../lib/format.ts";

/** What a comment is pinned to, as the composer and a thread name it. */
export interface Anchor {
  anchor: string;
  label: string;
}

/** A pin on a part: how many comments it holds, a check once every one sent to the agent is answered, and a ring
 * while the agent works on one. */
export function Pin({
  count,
  done,
  busy,
  onOpen,
}: {
  count: number;
  done: boolean;
  busy: boolean;
  onOpen: () => void;
}) {
  return (
    <button
      type="button"
      className={busy ? "kpin busy" : "kpin"}
      aria-label={`${count} comment${count === 1 ? "" : "s"}${done ? ", answered" : ""}`}
      onClick={(e) => {
        e.stopPropagation();
        onOpen();
      }}
      data-testid="comment-pin"
    >
      {done ? <Icon name="check" size="xs" /> : count}
    </button>
  );
}

/** Writes a comment on one part, kept as a note for people or sent to the thread that made the artifact. */
export function Composer({
  project,
  name,
  version,
  at,
  icon,
  thread,
  sheet,
  onSent,
  onCancel,
}: {
  project: string;
  name: string;
  version: number;
  at: Anchor;
  icon: IconName;
  thread: string;
  sheet: boolean;
  onSent: (toAgent: boolean) => void;
  onCancel: () => void;
}) {
  const c = useClient();
  const [text, setText] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const send = async (toAgent: boolean) => {
    if (!text.trim() || busy) return;
    setBusy(true);
    setErr("");
    try {
      await c.call(
        "artifactCommentPost",
        { project, name, version, anchor: at.anchor, label: at.label, text: text.trim(), toAgent },
        "artifactComment",
      );
      onSent(toAgent);
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const empty = !text.trim();
  const agent = (
    <button
      type="button"
      className={sheet ? "btnl pri" : "mbtn pri lg"}
      disabled={empty || busy}
      onClick={() => void send(true)}
      data-testid="comment-send-agent"
    >
      Send to the agent
    </button>
  );
  const note = (
    <button
      type="button"
      className={sheet ? "btnl sec" : "mbtn lg"}
      disabled={empty || busy}
      onClick={() => void send(false)}
      data-testid="comment-send-note"
    >
      Just comment
    </button>
  );
  return (
    <div className={sheet ? "kcompose ksheet" : "kcompose"} data-testid="comment-composer">
      <div className="kanchor">
        <Icon name={icon} size="xs" />
        <span data-testid="comment-anchor">{at.label}</span>
      </div>
      <textarea
        className="kta"
        aria-label="Comment"
        placeholder="Comment"
        rows={sheet ? 3 : 2}
        value={text}
        onChange={(e) => setText(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Escape") onCancel();
          if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) void send(true);
        }}
        // biome-ignore lint/a11y/noAutofocus: picking a part opens the composer to write the comment
        autoFocus
        data-testid="comment-text"
      />
      {err && (
        <p className="kerr" role="alert" data-testid="comment-error">
          {err}
        </p>
      )}
      {sheet ? (
        <>
          {agent}
          {note}
          <p className="kfine">{thread} wakes up, answers here and publishes the change.</p>
        </>
      ) : (
        <div className="kcbtns">
          {note}
          {agent}
        </div>
      )}
    </div>
  );
}

function Comment({ c, you }: { c: ArtifactCommentVm; you: string }) {
  return (
    <div className="kcm" data-testid="comment">
      <b>{c.authorName === you || !c.authorName ? "You" : c.authorName}</b>
      <time className="mono">{mark(c.createdMs)}</time>
      <p>{c.text}</p>
      <small>
        {c.toAgent ? "Sent to the agent" : "Comment only"}
        {c.pin !== c.anchor && ` · on ${c.label}`}
      </small>
    </div>
  );
}

/** One part's comments, oldest first, each followed by the agent's answers. */
export function CommentThread({
  comments,
  thread,
  working,
  shown,
  live,
  sheet,
  onShowLive,
}: {
  comments: ArtifactCommentVm[];
  thread: string;
  working: boolean;
  shown: number;
  live: number;
  sheet: boolean;
  onShowLive: () => void;
}) {
  const you = useAuth().auth.name;
  const newer = comments.some((c) => c.answeredIn > shown);
  return (
    <div className="kthread" data-testid="comment-thread">
      {comments.map((c) => (
        <div key={c.id} className="kthreadi">
          <Comment c={c} you={you} />
          {c.answers.map((a, i) => (
            <div key={a.id} className="kcm agent" data-testid="comment-answer">
              <b>{a.authorName || thread}</b>
              <time className="mono">{mark(a.createdMs)}</time>
              <p>{a.text}</p>
              {i === c.answers.length - 1 && c.answeredIn > 0 && (
                <span className="ktag">Addressed in v{c.answeredIn}</span>
              )}
            </div>
          ))}
          {c.toAgent && !c.answered && working && (
            <div className="kcm wait">
              <i className="kpulse" />
              <span>{thread} is on it</span>
            </div>
          )}
        </div>
      ))}
      {newer && live > shown && (
        <button
          type="button"
          className={sheet ? "btnl pri" : "mbtn pri lg"}
          onClick={onShowLive}
          data-testid="comment-show-live"
        >
          Show v{live}
        </button>
      )}
    </div>
  );
}
