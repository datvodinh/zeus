import type { MarksVm } from "@app/client";
import { cx } from "@app/ui";
import { useContext } from "react";
import { reactions } from "../../components/menu/ContextMenu.tsx";
import { ClientContext } from "../../hooks/useClient.ts";
import { undo } from "../../lib/later.ts";
import { navigate } from "../../lib/router.ts";
import { actions, chips, type MessageRef, removal } from "./actions.ts";

export function Reactions({ marks, m }: { marks?: MarksVm; m: MessageRef }) {
  const c = useContext(ClientContext);
  return (
    <span className="rx" data-testid="reactions">
      {chips(marks, reactions).map((r) => (
        <button
          key={r.emoji}
          type="button"
          aria-label={r.mine ? `${r.emoji}, yours` : r.emoji}
          onClick={(e) => {
            e.stopPropagation();
            if (c && r.mine) actions.react(c, m, r.emoji, false);
          }}
          data-testid="reaction"
        >
          {r.emoji}
          {r.count > 1 && ` ${r.count}`}
        </button>
      ))}
    </span>
  );
}

export function MarkLine({ marks, theirs }: { marks?: MarksVm; theirs?: boolean }) {
  if (!marks) return null;
  const { editedMs, forwardedTo, forwardedToTitle, forwardedFrom, forwardedFromTitle } = marks;
  if (!editedMs && !forwardedTo && !forwardedFrom) return null;
  return (
    <p className={cx("under", theirs && "theirs")} data-testid="message-marks">
      {editedMs > 0 && <span>{forwardedTo || forwardedFrom ? "Edited, " : "Edited"}</span>}
      {forwardedTo ? (
        <button type="button" onClick={() => navigate(`/t/${forwardedTo}`)} data-testid="forwarded-to">
          {editedMs > 0 ? "forwarded" : "Forwarded"} to <b>{forwardedToTitle || "a thread"}</b>
        </button>
      ) : (
        forwardedFrom && (
          <span data-testid="forwarded-from">
            {editedMs > 0 ? "forwarded" : "Forwarded"} from{" "}
            <b>{forwardedFromTitle || "the project’s chat"}</b>
          </span>
        )
      )}
    </p>
  );
}

export function ReplyQuote({ marks }: { marks?: MarksVm }) {
  if (!marks?.replyMessage) return null;
  const name = marks.replyAuthor === "coordinator" ? "" : marks.replyName;
  return (
    <span className="requote one" data-testid="quoted-reply">
      {[name, marks.replyExcerpt].filter(Boolean).join(": ")}
    </span>
  );
}

export function DeletedLine({ id, theirs }: { id: string; theirs: boolean }) {
  return (
    <p className={cx("under", theirs && "theirs")} data-testid="deleted-message">
      Deleted{" "}
      <button type="button" onClick={() => undo(removal(id))} data-testid="undo-delete">
        <b>Undo</b>
      </button>
    </p>
  );
}
