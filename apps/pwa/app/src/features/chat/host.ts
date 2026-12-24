import type { FleetView } from "@app/client";
import type { Project } from "@app/protocol";

export interface Host {
  name: string;
  away: boolean;
  standsIn: string;
  restoring: string;
  moving: boolean;
}

export function hostOf(p: Project | undefined, fleet: FleetView): Host {
  const name = (id = "") => fleet.machines.find((m) => m.id === id)?.name ?? "";
  const on = fleet.machines.find((m) => m.id === p?.coordinatorMachine);
  return {
    name: on?.name ?? "",
    away: on ? !on.online : p?.coordinatorState === "away",
    standsIn: name(p?.standbyFor),
    restoring: p?.coordinatorState === "restoring" ? name(p.restoringOn) : "",
    moving: p?.coordinatorState === "moving",
  };
}
