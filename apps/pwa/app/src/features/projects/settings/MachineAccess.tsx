import type { Project } from "@app/protocol";
import { AccessCell } from "../../../components/form/AccessCell.tsx";
import { accessOf, saveAccess } from "../../../components/machines/machineAccess.ts";
import { useClient, useView } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { toast } from "../../../lib/toast.ts";

export function MachineAccess({ p }: { p: Project }) {
  const c = useClient();
  const { reload } = useProjects();
  const { machines } = useView(["fleet"], (x) => x.core.fleet());
  const set = (id: string, to: "always" | "ask") =>
    void saveAccess(c, p, to === "always" ? [id] : [], to === "ask" ? [id] : []).then(reload, (e: Error) =>
      toast(e.message),
    );
  return (
    <div className="rows" data-testid="project-access">
      {machines
        .filter((m) => m.status === "approved" && m.role !== "capability")
        .map((m) => {
          const host = m.id === p.coordinatorMachine;
          return (
            <AccessCell
              key={m.id}
              label={m.name}
              sub={host ? "Runs this project" : undefined}
              access={accessOf(p, m.id)}
              fixed={host}
              onChange={(to) => set(m.id, to)}
              testId={`access-${m.id}`}
            />
          );
        })}
    </div>
  );
}
