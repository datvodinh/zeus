import { type MachineVm, phrase } from "@app/client";
import { useState } from "react";
import { projectFields } from "../../../components/machines/machineAccess.ts";
import { useBackups } from "../../../hooks/useBackups.ts";
import { useClient, useView } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { toast } from "../../../lib/toast.ts";

export function useCoordinator(project: string) {
  const c = useClient();
  const { projects, reload } = useProjects();
  const { machines } = useView(["fleet"], (x) => x.core.fleet());
  useView(["projects"], () => 0);
  const saved = useBackups();
  const backup = saved.backups.find((b) => b.project === project);
  const [asked, setAsked] = useState("");
  const p = projects.find((x) => x.id === project);
  const named = (id = "") => machines.find((m) => m.id === id);
  const host = named(p?.coordinatorMachine);
  const now = host?.status === "approved" ? host : undefined;
  const others = machines.filter((m) => m.status === "approved" && m.canHost && m.id !== now?.id);
  const lost = p?.lostWith ?? "";
  const home = named(p?.standbyFor);
  const restoring = p?.coordinatorState === "restoring" ? named(p.restoringOn) : undefined;
  const moving = p?.coordinatorState === "moving" ? now : undefined;
  const away = !!p?.coordinatorMachine && !now?.online;
  const restores = away && !!backup?.atMs && !p.standbyFor;
  const going = asked || restoring?.id || moving?.id || "";

  const update = async (change: { coordinatorMachine?: string; coordinatorStandby?: string }) => {
    if (!p) return;
    try {
      await c.request("projectUpdate", { ...projectFields(p), avatar: p.avatar, ...change });
      reload();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const state = () => {
    if (lost || (host && !now)) return "Removed";
    if (!now) return "No machine yet";
    if (restoring) return `Restoring on ${restoring.name}`;
    if (moving) return `Moving to ${moving.name}`;
    if (!now.online) return "Offline";
    return home ? `Until ${home.name} is back` : "Online";
  };
  return {
    p,
    now,
    gone: lost || host?.name || "None",
    lost,
    others,
    restores,
    going,
    backup,
    state: state(),
    isOff: (m: MachineVm) => (away && !restores) || !m.online || (!!going && going !== m.id),
    move: async (to: MachineVm) => {
      if (going) return;
      setAsked(to.id);
      await update({ coordinatorMachine: to.id });
      setAsked("");
    },
    setStandby: (id: string) => void update({ coordinatorStandby: id || "none" }),
    restore: async (to: MachineVm, words: string) => {
      if (!backup) return;
      setAsked(to.id);
      try {
        const box = await c.call("backupBox", { machine: to.id }, "boxKey");
        const key = phrase.restoreKey(words, project, to.id, backup.sealedKey, box.key);
        await c.request("backupRestore", { project, machine: to.id, key });
        reload();
        saved.reload();
      } finally {
        setAsked("");
      }
    },
  };
}
