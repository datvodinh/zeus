import type { Project } from "@app/protocol";
import { useState } from "react";
import { Gone } from "../../../components/chrome/Gone.tsx";
import { Page } from "../../../components/chrome/Page.tsx";
import { LookSheet } from "../../../components/look/index.ts";
import { useWideWindow } from "../../../hooks/page/useWide.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { backTo, navigate } from "../../../lib/router.ts";
import { MachineAccess } from "./MachineAccess.tsx";
import { Main } from "./Main.tsx";
import { RunsOn } from "./RunsOn.tsx";
import { useProjectEdit } from "./useProjectEdit.ts";

export function ProjectSettingsPage({ project, part }: { project: string; part?: string }) {
  const p = useProjects().projects.find((x) => x.id === project);
  const home = `/p/${project}`;
  if (!p) return <Gone what="Project" home="/" />;
  if (part !== "machines") return <Front p={p} />;
  return (
    <Page title="Machines" back={backTo(`${home}/settings`)} testId="project-machine-list">
      <MachineAccess p={p} />
    </Page>
  );
}

function Front({ p }: { p: Project }) {
  const edit = useProjectEdit(p);
  const [dressing, setDressing] = useState(false);
  const home = `/p/${p.id}`;
  return (
    <Page calm back={backTo(home)} backLabel={p.name} testId="project-settings">
      <Main
        p={p}
        edit={edit}
        onOpen={(to) =>
          to === "look"
            ? setDressing(true)
            : navigate(to === "host" ? `${home}/coordinator` : `${home}/settings/${to}`)
        }
        onClose={() => {}}
      />
      {dressing && <LookSheet look={edit.look} onLook={edit.wear} onClose={() => setDressing(false)} />}
    </Page>
  );
}

export function CoordinatorScreen({ project }: { project: string }) {
  const wide = useWideWindow();
  const p = useProjects().projects.find((x) => x.id === project);
  const home = `/p/${project}`;
  return (
    <Page
      title="Runs on"
      sub={p?.name}
      back={backTo(wide ? home : `${home}/settings`, wide ? home : "")}
      testId="coordinator"
    >
      <RunsOn project={project} />
    </Page>
  );
}
