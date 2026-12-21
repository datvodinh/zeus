import type { MachineVm } from "@app/client";
import type { Project } from "@app/protocol";
import { AccessCell } from "../../components/form/AccessCell.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { accessOf, saveAccess } from "../../components/machines/machineAccess.ts";
import { useClient } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { toast } from "../../lib/toast.ts";

/** The projects that can use a computer (design system 72), each with its access. A change is saved at once:
 * Always asks for your passkey, Ask takes the computer back from the project. */
export function MachineProjects({ m }: { m: MachineVm }) {
  const c = useClient();
  const { projects, reload } = useProjects();
  if (projects.length === 0) return null;
  const set = async (p: Project, to: "always" | "ask") => {
    try {
      await saveAccess(c, p, to === "always" ? [m.id] : [], to === "ask" ? [m.id] : []);
      reload();
      toast(
        to === "always" ? `${p.name} can always use ${m.name}` : `${p.name} asks before it uses ${m.name}`,
      );
    } catch (e) {
      toast((e as Error).message);
    }
  };
  return (
    <Grp head="Projects That Can Use It" testId="machine-projects">
      {projects.map((p) => {
        const host = p.coordinatorMachine === m.id;
        return (
          <AccessCell
            key={p.id}
            label={p.name}
            sub={host ? "Its coordinator runs here" : undefined}
            access={accessOf(p, m.id)}
            fixed={host}
            onChange={(to) => void set(p, to)}
            testId={`access-${p.id}`}
          />
        );
      })}
    </Grp>
  );
}
