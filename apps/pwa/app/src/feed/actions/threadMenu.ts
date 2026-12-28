import type { Client, ThreadVm } from "@app/client";
import type { MenuContent } from "../../components/menu/menu.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";

type Act = "resolve" | "reopen" | "pause" | "resume" | "stop";

const undone: Partial<Record<Act, [string, Act]>> = {
  resolve: ["Marked as done", "reopen"],
  reopen: ["Reopened", "resolve"],
};

export async function threadAct(c: Client, id: string, action: Act | "retry", undo = true) {
  try {
    await c.request("threadAct", { thread: id, action });
  } catch (e) {
    toast((e as Error).message);
    return;
  }
  const back = undo && action !== "retry" ? undone[action] : undefined;
  if (back) toast(back[0], "Undo", () => void threadAct(c, id, back[1], false));
}

export function threadMenu(c: Client, id: string, t: ThreadVm | undefined): MenuContent {
  const state = t?.state ?? "";
  const live = ["working", "needs_you", "paused", "review_ready"].includes(state);
  return {
    testId: "thread-menu",
    items: [
      { label: "Open", onSelect: () => navigate(`/t/${id}`), testId: "hold-open-thread" },
      state === "done"
        ? { label: "Reopen", onSelect: () => void threadAct(c, id, "reopen"), testId: "hold-reopen-thread" }
        : {
            label: "Mark as Done",
            onSelect: () => void threadAct(c, id, "resolve"),
            testId: "hold-resolve-thread",
          },
      ...(live
        ? [
            {
              label: "Stop",
              danger: true,
              divider: true,
              onSelect: () => void threadAct(c, id, "stop"),
              testId: "hold-stop-thread",
            },
          ]
        : []),
    ],
  };
}
