import type { MachineVm } from "@app/client";
import { Segmented, useDesk } from "@app/ui";
import { useState } from "react";
import { NavButton } from "../components/chrome/NavButton.tsx";
import { Page } from "../components/chrome/Page.tsx";
import { Turning } from "../components/chrome/Turning.tsx";
import { AgentScreen, AgentsScreen } from "../features/agents/index.ts";
import { ConnectionScreen, ConnectionsScreen } from "../features/connections/index.ts";
import { DesktopGrid } from "../features/desktops/index.ts";
import { MachineScreen, MachinesScreen } from "../features/machines/index.ts";
import { navigate } from "../lib/router.ts";

const machineTabs = ["Machines", "Agents", "Keys"] as const;
type MachineTab = (typeof machineTabs)[number];

const machinesHome = (tab: MachineTab) =>
  tab === "Machines" ? "/machines" : tab === "Keys" ? "/machines/connections" : "/machines/agents";

const adds: Partial<Record<MachineTab, [string, string]>> = {
  Machines: ["Add a Machine", "add-machine"],
  Keys: ["Add a Key", "add-connection"],
};

interface MachinePlace {
  tab: MachineTab;
  id?: string;
  adding?: boolean;
}

export function machinePlace(path: string): MachinePlace | undefined {
  if (path !== "/machines" && !path.startsWith("/machines/")) return undefined;
  const tab =
    machineTabs.find((t) => t !== "Machines" && `${path}/`.startsWith(`${machinesHome(t)}/`)) ?? "Machines";
  const [id] = path
    .slice(machinesHome(tab).length + 1)
    .split("/")
    .map(decodeURIComponent);
  if (tab === "Machines" && id === "new") return { tab, adding: true };
  return { tab, id: id || undefined };
}

const screens = (m: MachineVm) => <DesktopGrid m={m} />;

export function machineItem({ tab, id }: MachinePlace) {
  if (!id) return undefined;
  if (tab === "Machines") return <MachineScreen key={id} id={id} screens={screens} />;
  if (tab === "Agents") return <AgentScreen key={id} id={id} />;
  return <ConnectionScreen key={id} name={id} />;
}

/** On a phone the machines, the agents and the keys are one place. On the desk the agents and the keys are places of the strip,
 *  and this is the page of the machines alone. */
export function MachinesPage({ tab, id, adding }: MachinePlace) {
  const wide = useDesk();
  const [added, setAdded] = useState(0);
  const add = adds[tab];
  const plus = add && (
    <NavButton icon="plus" label={add[0]} onClick={() => setAdded((n) => n + 1)} testId={add[1]} />
  );
  if (wide)
    return (
      <Page kind="list" tab title="Machines" right={plus} testId="machines-page">
        <MachinesScreen adding={adding} addPress={added} on={id} />
      </Page>
    );
  const apart = tab === "Keys";
  return (
    <Page
      kind="list"
      tab={!apart}
      title={apart ? tab : undefined}
      back={apart ? "/machines/agents" : undefined}
      testId="machines-page"
      tabs={
        apart ? undefined : (
          <Segmented
            options={machineTabs.slice(0, 2)}
            value={tab}
            label="Machines"
            onChange={(v) => navigate(machinesHome(v), true)}
            testIds={(v) => `machines-tab-${v.toLowerCase()}`}
          />
        )
      }
      right={plus}
    >
      <Turning at={machineTabs.indexOf(tab)}>
        {tab === "Machines" && <MachinesScreen adding={adding} addPress={added} on={id} />}
        {tab === "Agents" && <AgentsScreen />}
        {tab === "Keys" && <ConnectionsScreen addPress={added} />}
      </Turning>
    </Page>
  );
}
