import { useView } from "../../hooks/useClient.ts";
import { useDeletes } from "./deletes.ts";

/** Inbox's count on the Mac sidebar and the phone's tab bar: open questions and the setup steps that wait for you,
 * less the items folded to "Deleted · Undo" or already deleted. */
export function useInboxCount(): number {
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  const d = useDeletes();
  const kept = (id: string) => !d.undoable(id) && !d.gone(id);
  return (
    inbox.questions.filter((q) => kept(q.id)).length +
    inbox.pending.filter((a) => !a.question && kept(a.id)).length +
    inbox.logins.length
  );
}
