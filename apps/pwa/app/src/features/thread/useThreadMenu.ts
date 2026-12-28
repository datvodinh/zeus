import type { Client, ThreadView, ThreadVm } from "@app/client";
import { useDesk } from "@app/ui";
import type { MoreItem } from "../../components/chrome/MoreMenu.tsx";
import { openMenu } from "../../components/menu/menu.ts";
import { threadAct } from "../../feed/actions/threadMenu.ts";
import { useClient } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { inbound } from "../../lib/settings/inbound.ts";
import { seedThread } from "../../lib/threadSeed.ts";
import { toast } from "../../lib/toast.ts";
import { useThreadEditor } from "./useThreadEditor.ts";

export function useThreadMenu(id: string, tv: ThreadView): MoreItem[] {
  const c = useClient();
  const wide = useDesk();
  const editor = useThreadEditor(tv);
  const t = tv.thread;
  const act = (action: "pause" | "resume" | "resolve" | "reopen") => () => void threadAct(c, id, action);
  const items: MoreItem[] = [];
  if (t?.state === "paused") items.push({ label: "Resume", onClick: act("resume"), testId: "resume" });
  else if (t?.state === "working" && t.active)
    items.push({ label: "Pause", onClick: act("pause"), testId: "pause" });
  items.push({
    label: "New Thread",
    onClick: () => {
      seedThread({ from: id });
      navigate(`/p/${t?.project}/threads/new`);
    },
    testId: "new-thread",
  });
  if (editor && wide)
    items.push({
      label: "Open VS Code",
      onClick: () => navigate(`/t/${id}/editor`),
      testId: "thread-editor",
    });
  if (t?.inbound) items.push(ownChoice(c, t));
  items.push(
    t?.state === "done"
      ? { label: "Reopen", onClick: act("reopen"), divider: true, testId: "reopen" }
      : { label: "Mark as Done", onClick: act("resolve"), divider: true, testId: "resolve" },
  );
  return items;
}

function ownChoice(c: Client, t: ThreadVm): MoreItem {
  const set = (to: string) =>
    void c.request("threadSetInbound", { thread: t.id, inbound: to }).catch((e: Error) => toast(e.message));
  return {
    label: "Threads can message",
    value: inbound.find((x) => x.value === t.inbound)?.label,
    onClick: (from) =>
      from &&
      openMenu({
        from,
        items: [{ value: "", label: "As in Settings" }, ...inbound].map((x) => ({
          label: x.label,
          on: x.value === t.inbound,
          onSelect: () => set(x.value),
        })),
        testId: "inbound-menu",
      }),
    testId: "inbound",
  };
}
