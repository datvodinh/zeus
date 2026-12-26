import { useHeld } from "../../feed/question/held.ts";
import { useView } from "../../hooks/useClient.ts";
import { useLater } from "../../lib/later.ts";
import { type Item, inboxItems } from "./items.ts";

export function useItems(): { items: Item[]; loaded: boolean } {
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  const answered = useHeld();
  const out = useLater();
  const { loaded } = inbox;
  return { items: loaded ? inboxItems(inbox, (id) => answered.has(id) || out.has(id)) : [], loaded };
}

export const useInboxCount = (): number => useItems().items.length;
