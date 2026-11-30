import type { ThreadVm } from "@app/client";
import { Icon } from "@app/ui";
import { navigate } from "../../lib/router.ts";

/** A thread named in a sentence, with its state. */
export function ThreadTag({ id, title, thread }: { id: string; title: string; thread?: ThreadVm }) {
  return (
    <button
      type="button"
      className={`ttag${thread?.state === "needs_you" ? " needs" : ""}`}
      onClick={() => navigate(`/t/${id}`)}
      data-testid="thread-tag"
    >
      {thread?.state === "done" ? <Icon name="check" size="xs" /> : <span className="dot" />}
      {thread?.title || title}
    </button>
  );
}
