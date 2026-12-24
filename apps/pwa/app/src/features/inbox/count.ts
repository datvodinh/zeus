import { useHeld } from "../../feed/question/held.ts";
import { useView } from "../../hooks/useClient.ts";
import { useLater } from "../../lib/later.ts";
import { type Item, inboxItems } from "./items.ts";

export function useItems(): { items: Item[]; loaded: boolean } {
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  const answered = useHeld();
  const out = useLater();
  return {
    items: inboxItems(inbox, (id) => answered.has(id) || out.has(id)),
    loaded: inbox.loaded,
  };
}

export const useInboxCount = (): number => useItems().items.length;
