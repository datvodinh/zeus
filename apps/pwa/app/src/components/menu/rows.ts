import type { Client } from "@app/client";
import type { Project } from "@app/protocol";
import { toast } from "../../lib/toast.ts";
import type { MenuContent } from "./menu.ts";

/** A project row's menu, as the iPhone's hold and the Mac's right-click: Pin, Mute, Archive. */
export function projectMenu(c: Client, p: Project, reload: () => void): MenuContent {
  const flag = async (f: { pinned?: boolean; muted?: boolean; archived?: boolean }, done: string) => {
    try {
      await c.request("projectFlags", { id: p.id, ...f });
    } catch (e) {
      toast((e as Error).message);
      return;
    }
    reload();
    toast(done);
  };
  return {
    testId: "project-menu",
    items: [
      {
        label: p.pinned ? "Unpin" : "Pin",
        icon: "pin",
        onSelect: () => void flag({ pinned: !p.pinned }, p.pinned ? "Unpinned" : "Pinned"),
        testId: "hold-pin-project",
      },
      {
        label: p.muted ? "Unmute" : "Mute",
        icon: "bell",
        onSelect: () => void flag({ muted: !p.muted }, p.muted ? "Unmuted" : "Muted"),
        testId: "hold-mute-project",
      },
      {
        label: "Archive",
        icon: "archive",
        onSelect: () => void flag({ archived: true }, "Archived"),
        testId: "hold-archive-project",
      },
    ],
  };
}

/** A schedule row's menu: Run Now, then Pause or Resume. */
export function scheduleMenu(
  c: Client,
  s: { id: string; name: string; state: string },
  after?: () => void,
): MenuContent {
  const act = async (action: string, done: string) => {
    try {
      await c.request("scheduleAct", { id: s.id, action });
    } catch (e) {
      toast((e as Error).message);
      return;
    }
    after?.();
    toast(done);
  };
  return {
    testId: "schedule-menu",
    items: [
      {
        label: "Run Now",
        icon: "play",
        onSelect: () => void act("run_now", `Running ${s.name}`),
        testId: "hold-run-now",
      },
      s.state === "paused"
        ? {
            label: "Resume",
            icon: "refresh",
            onSelect: () => void act("resume", "Resumed"),
            testId: "hold-resume",
          }
        : {
            label: "Pause",
            icon: "pause",
            onSelect: () => void act("pause", "Paused"),
            testId: "hold-pause",
          },
    ],
  };
}
