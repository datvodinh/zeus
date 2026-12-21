import { type Client, stepped } from "@app/client";
import type { Project } from "@app/protocol";

/** Whether a project may run threads on a machine: always, for one open thread, or only after it asks. */
export type Access = "always" | "once" | "ask";

export function accessOf(p: Project, machine: string): Access {
  if (p.coordinatorMachine === machine || p.machines.includes(machine)) return "always";
  return p.machinesOnce.includes(machine) ? "once" : "ask";
}

/** The fields a project's settings save carries besides what it changes: project.update writes them all. */
export function projectFields(p: Project) {
  return {
    id: p.id,
    name: p.name,
    instructions: p.instructions,
    repos: p.repos,
    sessionVisibility: p.sessionVisibility,
    icon: p.icon,
    color: p.color,
  };
}

/** Lets a project always use machines, or takes them back. Allowing asks for your passkey when the broker wants it. */
export function saveAccess(c: Client, p: Project, allow: string[], revoke: string[]) {
  return stepped(() =>
    c.request("projectUpdate", { ...projectFields(p), allowMachines: allow, revokeMachines: revoke }),
  );
}
