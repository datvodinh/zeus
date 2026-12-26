import type { MachineVm } from "@app/client";
import type { Project } from "@app/protocol";
import { Page } from "../../../components/chrome/Page.tsx";
import { AccessCell } from "../../../components/form/AccessCell.tsx";
import { accessOf, saveAccess } from "../../../components/machines/machineAccess.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { toast } from "../../../lib/toast.ts";
import { machinePath } from "../../../lib/window/desktop.ts";

export function ProjectsPage({ m }: { m: MachineVm }) {
  const c = useClient();
  const { projects, reload } = useProjects();
  const set = async (p: Project, to: "always" | "ask") => {
    try {
      await saveAccess(c, p, to === "always" ? [m.id] : [], to === "ask" ? [m.id] : []);
      reload();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  return (
    <Page title="Projects" sub={m.name} back={machinePath(m.id)} testId="machine-projects">
      <div className="rows">
        {projects.map((p) => {
          const host = p.coordinatorMachine === m.id;
          return (
            <AccessCell
              key={p.id}
              label={p.name}
              sub={host ? "Runs here" : undefined}
              access={accessOf(p, m.id)}
              fixed={host}
              onChange={(to) => void set(p, to)}
              testId={`access-${p.id}`}
            />
          );
        })}
      </div>
    </Page>
  );
}
