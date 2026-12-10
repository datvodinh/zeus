import type { MarksVm } from "@app/client";
import { useContext } from "react";
import { reactions } from "../../components/menu/ContextMenu.tsx";
import { ClientContext } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { actions, chips, type MessageRef } from "./actions.ts";

/** A message's reactions (design system 44): the emoji, a count above one, a lighter fill when it is yours. */
export function ReactionRow({ marks, m, hang = false }: { marks?: MarksVm; m: MessageRef; hang?: boolean }) {
  const c = useContext(ClientContext);
  const shown = chips(marks, reactions);
  if (!shown.length) return null;
  return (
    <div className={hang ? "reacts hang" : "reacts"} data-testid="reactions">
      {shown.map((r) => (
        <button
          key={r.emoji}
          type="button"
          className={r.mine ? "react mine" : "react"}
          aria-label={r.mine ? `${r.emoji}, yours` : r.emoji}
          onClick={() => c && r.mine && actions.react(c, m, r.emoji, false)}
          data-testid="reaction"
        >
          {r.emoji}
          {r.count > 1 && <span>{r.count}</span>}
        </button>
      ))}
    </div>
  );
}

export const hasLine = (m?: MarksVm) => !!m && (m.editedMs > 0 || !!m.forwardedTo || !!m.forwardedFrom);

/** The line under a message (design system 46): "Edited", "Forwarded to …" that opens it, or "Forwarded from …". */
export function MarkLine({ marks, mine = false }: { marks?: MarksVm; mine?: boolean }) {
  if (!marks || !hasLine(marks)) return null;
  return (
    <div className={mine ? "markline mine" : "markline"} data-testid="message-marks">
      {marks.editedMs > 0 && <span>Edited</span>}
      {marks.editedMs > 0 && (marks.forwardedTo || marks.forwardedFrom) && <span>·</span>}
      {marks.forwardedTo ? (
        <button type="button" onClick={() => navigate(`/t/${marks.forwardedTo}`)} data-testid="forwarded-to">
          Forwarded to <b>{marks.forwardedToTitle || "a thread"}</b>
        </button>
      ) : (
        marks.forwardedFrom && (
          <span data-testid="forwarded-from">
            Forwarded from <b>{marks.forwardedFromTitle || "project chat"}</b>
          </span>
        )
      )}
    </div>
  );
}

/** The message a reply answers, one line over your words: who wrote it, then its start. */
export function ReplyQuote({ marks }: { marks?: MarksVm }) {
  if (!marks?.replyMessage) return null;
  const name = marks.replyAuthor === "coordinator" ? "" : marks.replyName;
  return (
    <div className="rquote" data-testid="quoted-reply">
      {name && <b>{name} </b>}
      {marks.replyExcerpt}
    </div>
  );
}

/** A message you deleted, for five seconds: "Deleted · Undo" in its place. */
export function DeletedLine({ id, leading }: { id: string; leading: boolean }) {
  return (
    <div className={leading ? "deleted" : "deleted mine"} data-testid="deleted-message">
      <span>Deleted</span>
      <span>·</span>
      <button type="button" onClick={() => actions.undo(id)} data-testid="undo-delete">
        Undo
      </button>
    </div>
  );
}
