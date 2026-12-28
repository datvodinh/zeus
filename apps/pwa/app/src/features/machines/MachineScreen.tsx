import type { MachineVm } from "@app/client";
import type { ReactNode } from "react";
import { Gone } from "../../components/chrome/Gone.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { useMachines } from "../../hooks/machines/useMachines.ts";
import { useView } from "../../hooks/useClient.ts";
import { MainPage } from "./page/Main.tsx";
import { NodePage } from "./page/Node.tsx";
import { WaitingPage } from "./page/Waiting.tsx";
import { WorkerSettings } from "./settings/WorkerSettings.tsx";

export function MachineScreen({ id, screens }: { id: string; screens?: (m: MachineVm) => ReactNode }) {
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
  if (m.role === "capability") return <NodePage m={m} />;
  return (
    <MainPage
      m={m}
      info={info}
      reload={reload}
      screens={screens?.(m)}
      settings={info && <WorkerSettings m={info} reload={reload} />}
    />
  );
}
