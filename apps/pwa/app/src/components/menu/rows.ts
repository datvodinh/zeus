import type { Client } from "@app/client";
import type { Project } from "@app/protocol";
import { openProjectSettings } from "../../lib/projectSettings.ts";
import { toast } from "../../lib/toast.ts";
import type { MenuContent } from "./menu.ts";

interface Flags {
  pinned?: boolean;
  muted?: boolean;
  archived?: boolean;
  close?: string;
}

export async function flagProject(
  c: Client,
  p: Project,
  f: Flags,
  reload: () => void,
  done?: string,
): Promise<boolean> {
  try {
    await c.request("projectFlags", { id: p.id, ...f });
  } catch (e) {
    toast((e as Error).message);
    return false;
  }
  reload();
  if (done) toast(done, "Undo", () => void flagProject(c, p, { archived: false }, reload));
  return true;
}

export function projectMenu(c: Client, p: Project, reload: () => void): MenuContent {
  const flag = (f: Flags, done?: string) => flagProject(c, p, f, reload, done);
  return {
    testId: "project-menu",
    items: [
      {
        label: p.pinned ? "Unpin" : "Pin",
        onSelect: () => void flag({ pinned: !p.pinned }),
        testId: "hold-pin-project",
      },
      {
        label: p.muted ? "Unmute" : "Mute",
        onSelect: () => void flag({ muted: !p.muted }),
        testId: "hold-mute-project",
      },
      { label: "Settings…", onSelect: () => openProjectSettings(p.id), testId: "hold-project-settings" },
      {
        label: "Archive",
        danger: true,
        divider: true,
        onSelect: () => void flag({ archived: true }, "Archived"),
        testId: "hold-archive-project",
      },
    ],
  };
}

export function scheduleMenu(
  c: Client,
  s: { id: string; name: string; state: string },
  after?: () => void,
): MenuContent {
  const act = async (action: string, done?: string) => {
    try {
      await c.request("scheduleAct", { id: s.id, action });
    } catch (e) {
      toast((e as Error).message);
      return;
    }
    after?.();
    if (done) toast(done);
  };
  const paused = s.state === "paused";
  return {
    testId: "schedule-menu",
    items: [
      {
        label: "Run Now",
        onSelect: () => void act("run_now", `Running ${s.name}`),
        testId: "hold-run-now",
      },
      paused
        ? { label: "Resume", onSelect: () => void act("resume"), testId: "hold-resume" }
        : { label: "Pause", onSelect: () => void act("pause"), testId: "hold-pause" },
    ],
  };
}
