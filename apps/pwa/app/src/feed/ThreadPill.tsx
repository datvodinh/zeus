import type { ThreadVm } from "@app/client";
import { Icon } from "@app/ui";
import { useContext } from "react";
import { useHold } from "../components/menu/useHold.ts";
import { lookOf, ThreadIcon } from "../components/thread/ThreadIcon.tsx";
import { ClientContext } from "../hooks/useClient.ts";
import { clock } from "../lib/format.ts";
import { navigate } from "../lib/router.ts";
import { threadMenu } from "./actions/threadMenu.tsx";

/** What every place writes for a thread at rest: "Done · 10:48", whatever its plan says. */
export const doneWords = (t: ThreadVm) => `Done · ${clock(t.updatedMs)}`;

/** A thread's state in words, at the far end of its pill. */
export function pillWords(t: ThreadVm): string {
  const look = lookOf(t);
  if (look === "failed") return "Failed";
  if (look === "needs") return "Needs you";
  if (look === "done") return doneWords(t);
  if (look === "idle") return "Paused";
  if (t.state !== "working") return "Starting";
  return t.planTotal > 0 && t.planNow > 0 ? `Step ${t.planNow} of ${t.planTotal}` : "Working";
}

/** A thread the coordinator started or moved, as a row in the chat (design system 68): a white pill 44 tall with a
 * hairline, the thread's icon in its state's color, its name in full ink, the state in words and a chevron. A click
 * opens the thread; a right-click or a hold peeks at it. */
export function ThreadPill({ t }: { t: ThreadVm }) {
  const c = useContext(ClientContext);
  const hold = useHold(() => (c ? threadMenu(c, t.id, t) : null));
  const words = pillWords(t);
  return (
    <button
      {...hold}
      type="button"
      className="tpill"
      onClick={() => navigate(`/t/${t.id}`)}
      aria-label={`${t.title}, ${words}`}
      data-testid="thread-chip"
    >
      <ThreadIcon t={t} />
      <b>{t.title}</b>
      <span className={t.state === "needs_you" ? "tpill-state strong" : "tpill-state"}>{words}</span>
      <Icon name="chevR" size="xs" />
    </button>
  );
}
