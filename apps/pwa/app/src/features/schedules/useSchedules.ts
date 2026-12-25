import type { Client } from "@app/client";
import type { Schedule } from "@app/protocol";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { later, useLater } from "../../lib/later.ts";
import { toast } from "../../lib/toast.ts";

export interface Schedules {
  list: Schedule[];
  loaded: boolean;
  reload: () => void;
  act: (id: string, action: string) => Promise<boolean>;
  remove: (id: string) => void;
}

const read = (project: string) => (c: Client) => c.call("scheduleList", { project }, "schedules");
const kept = (project: string) => `schedules:${project}`;

/** Reads the Agenda, or a project's Schedules, before it is opened, so it is whole in its first frame. */
export function useSchedulesAhead(project = "") {
  useLoad(read(project), [project], kept(project));
}

export function useSchedules(projects: string[], project = ""): Schedules {
  const c = useClient();
  const out = useLater();
  const streams = projects.map((p) => `schedules:${p}`);
  const moved = useView(streams, (x) =>
    x.core
      .cursors()
      .filter((at) => streams.includes(at.stream))
      .map((at) => at.sinceSeq)
      .join(),
  );
  const { data, reload } = useLoad(read(project), [project, moved], kept(project));
  const act = async (id: string, action: string) => {
    try {
      await c.request("scheduleAct", { id, action });
      reload();
      return true;
    } catch (e) {
      toast((e as Error).message);
      return false;
    }
  };
  const remove = (id: string) =>
    later(id, "Deleted", async () => {
      await c.request("scheduleAct", { id, action: "delete" });
      reload();
    });
  const list = (data?.schedules ?? []).filter((s) => !out.has(s.id));
  return { list, loaded: !!data, reload, act, remove };
}

export const byNext = (a: Schedule, b: Schedule) => rank(a) - rank(b) || a.name.localeCompare(b.name);

function rank(s: Schedule): number {
  if (s.state === "pending_approval") return 0;
  return s.state === "paused" || !s.nextRunMs ? Number.MAX_SAFE_INTEGER : Number(s.nextRunMs);
}
