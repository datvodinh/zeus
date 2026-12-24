import type { MachineVm } from "@app/client";
import type { ReactNode } from "react";
import { Gone } from "../../components/chrome/Gone.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { useMachines } from "../../hooks/machines/useMachines.ts";
import { useView } from "../../hooks/useClient.ts";
import { AgentsPage } from "./page/Agents.tsx";
import { DetailsPage } from "./page/Details.tsx";
import { MainPage } from "./page/Main.tsx";
import { NodePage } from "./page/Node.tsx";
import { ProjectsPage } from "./page/Projects.tsx";
import { WaitingPage } from "./page/Waiting.tsx";
import { WorkerSettings } from "./settings/WorkerSettings.tsx";

export function MachineScreen({
  id,
  part,
  screens,
}: {
  id: string;
  part?: string;
  screens?: (m: MachineVm) => ReactNode;
}) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const { machines, reload } = useMachines(15000);
  const m = fleet.machines.find((x) => x.id === id && x.status !== "revoked");
  const info = machines.find((x) => x.id === id);
  if (!m)
    return fleet.loaded ? (
      <Gone what="Machine" home="/machines" />
    ) : (
      <Page title="Machine" back="/machines" />
    );
  if (m.status === "pending") return <WaitingPage machine={m} />;
  if (part === "agents") return <AgentsPage m={m} info={info} />;
  if (part === "projects") return <ProjectsPage m={m} />;
  if (part === "details")
    return (
      <DetailsPage
        m={m}
        info={info}
        reload={reload}
        settings={info && <WorkerSettings m={info} reload={reload} />}
      />
    );
  if (m.role === "capability") return <NodePage m={m} />;
  return <MainPage m={m} info={info} screens={screens?.(m)} />;
}
