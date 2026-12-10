import type { Client, ThreadVm } from "@app/client";
import type { MenuContent } from "../../components/menu/menu.ts";
import { stateLine } from "../../components/thread/stateLine.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";

const words: Record<string, string> = {
  working: "Working",
  needs_you: "Needs you",
  review_ready: "Ready for review",
  done: "Done",
  failed: "Failed",
  paused: "Paused",
};

/** The thread behind a link, over its menu: its title, where it is, and its latest words. */
function ThreadPeek({ t }: { t: ThreadVm }) {
  const line = stateLine(t);
  return (
    <div className="tpeek" data-testid="thread-peek">
      <b>{t.title}</b>
      <span>
        {t.state === "working" && t.planTotal > 0
          ? `Working · step ${t.planNow} of ${t.planTotal}`
          : (words[t.state] ?? "Starting")}
      </span>
      {line && line !== words[t.state] && <p>{line}</p>}
    </div>
  );
}

function act(c: Client, id: string, action: "resolve" | "reopen" | "stop", undo: boolean) {
  void c
    .request("threadAct", { thread: id, action })
    .then(() => {
      if (!undo) return;
      toast(action === "resolve" ? "Resolved" : "Reopened", "Undo", () =>
        act(c, id, action === "resolve" ? "reopen" : "resolve", false),
      );
    })
    .catch((e: Error) => toast(e.message));
}

/** A thread link's menu (design system 06): a peek of the thread, then Open, Resolve or Reopen, and Stop. */
export function threadMenu(c: Client, id: string, t: ThreadVm | undefined): MenuContent {
  const state = t?.state ?? "";
  const live = ["working", "needs_you", "paused", "review_ready"].includes(state);
  return {
    testId: "thread-menu",
    peek: t ? <ThreadPeek t={t} /> : undefined,
    items: [
      { label: "Open", icon: "chevR", onSelect: () => navigate(`/t/${id}`), testId: "hold-open-thread" },
      state === "done"
        ? {
            label: "Reopen",
            icon: "refresh",
            onSelect: () => act(c, id, "reopen", true),
            testId: "hold-reopen-thread",
          }
        : {
            label: "Resolve",
            icon: "check",
            onSelect: () => act(c, id, "resolve", true),
            testId: "hold-resolve-thread",
          },
      ...(live
        ? [
            {
              label: "Stop",
              icon: "stop" as const,
              danger: true,
              divider: true,
              onSelect: () => act(c, id, "stop", false),
              testId: "hold-stop-thread",
            },
          ]
        : []),
    ],
  };
}
