import type { Project } from "@app/protocol";
import { AccessCell } from "../../components/form/AccessCell.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { type Access, accessOf } from "../../components/machines/machineAccess.ts";
import { useView } from "../../hooks/useClient.ts";

/** What a settings sheet changed and has not saved: a machine set to Always or back to Ask. */
export type AccessEdits = Record<string, "always" | "ask">;

/** The ids a save allows always and takes back, less what the project already has that way. */
export function accessChanges(p: Project, edits: AccessEdits): { allow: string[]; revoke: string[] } {
  const changed = Object.entries(edits).filter(([m, to]) => accessOf(p, m) !== to);
  return {
    allow: changed.filter(([, to]) => to === "always").map(([m]) => m),
    revoke: changed.filter(([, to]) => to === "ask").map(([m]) => m),
  };
}

/** The machines of a project's settings (design system 72): every computer that runs threads, with whether this
 * project may use it. The coordinator's computer is always one of them. */
export function ProjectMachines({
  p,
  edits,
  onChange,
}: {
  p: Project;
  edits: AccessEdits;
  onChange: (edits: AccessEdits) => void;
}) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const machines = fleet.machines.filter((m) => m.status === "approved" && m.role !== "capability");
  if (machines.length === 0) return null;
  return (
    <Grp head="Machines" testId="project-machines">
      {machines.map((m) => {
        const host = m.id === p.coordinatorMachine;
        const access: Access = edits[m.id] ?? accessOf(p, m.id);
        return (
          <AccessCell
            key={m.id}
            label={m.name}
            sub={host ? "The coordinator runs here" : undefined}
            access={access}
            fixed={host}
            onChange={(to) => onChange({ ...edits, [m.id]: to })}
            testId={`access-${m.id}`}
          />
        );
      })}
    </Grp>
  );
}
