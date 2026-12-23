import type { MachineVm } from "@app/client";
import { Segmented } from "@app/ui";
import { type CSSProperties, useState } from "react";
import { NavButton } from "../components/chrome/NavButton.tsx";
import { Page } from "../components/chrome/Page.tsx";
import { AgentScreen, AgentsScreen } from "../features/agents/index.ts";
import { ConnectionScreen, ConnectionsScreen } from "../features/connections/index.ts";
import { DesktopGrid } from "../features/desktops/index.ts";
import { MachineScreen, MachinesScreen } from "../features/machines/index.ts";
import { PlaceContext } from "../hooks/page/usePlace.ts";
import { useWay } from "../hooks/page/useWay.ts";
import { useWideWindow } from "../hooks/page/useWide.ts";
import { navigate } from "../lib/router.ts";
import { addressOf } from "./mac/pane.ts";

export const machineTabs = ["Machines", "Agents", "Connections"] as const;
export type MachineTab = (typeof machineTabs)[number];

export const machinesHome = (tab: MachineTab) =>
  tab === "Machines" ? "/machines" : `/machines/${tab.toLowerCase()}`;

const adds: Partial<Record<MachineTab, [string, string]>> = {
  Machines: ["Add a Machine", "add-machine"],
  Connections: ["Add a Connection", "add-connection"],
};

export interface MachinePlace {
  tab: MachineTab;
  id?: string;
  part?: string;
  adding?: boolean;
}

export function machinePlace(path: string): MachinePlace | undefined {
  if (path !== "/machines" && !path.startsWith("/machines/")) return undefined;
  const tab =
    machineTabs.find((t) => t !== "Machines" && `${path}/`.startsWith(`${machinesHome(t)}/`)) ?? "Machines";
  const [id, part] = path
    .slice(machinesHome(tab).length + 1)
    .split("/")
    .map(decodeURIComponent);
  if (tab === "Machines" && id === "new") return { tab, adding: true };
  return { tab, id: id || undefined, part };
}

const screens = (m: MachineVm) => <DesktopGrid m={m} />;

export function machineItem({ tab, id, part }: MachinePlace) {
  if (!id) return undefined;
  const key = `${id}/${part ?? ""}`;
  if (tab === "Machines") return <MachineScreen key={key} id={id} part={part} screens={screens} />;
  if (tab === "Agents") return <AgentScreen key={key} id={id} />;
  return <ConnectionScreen key={key} name={id} />;
}

export function MachinesPage({ tab, id, adding }: MachinePlace) {
  const wide = useWideWindow();
  const [added, setAdded] = useState(0);
  const turn = useWay(machineTabs.indexOf(tab));
  const add = adds[tab];
  const apart = !wide && tab === "Connections";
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
            options={wide ? machineTabs : machineTabs.slice(0, 2)}
            value={tab}
            place={wide ? "tabs" : undefined}
            label="Machines"
            onChange={(v) => navigate(wide ? addressOf(machinesHome(v)) : machinesHome(v), true)}
            testIds={(v) => `machines-tab-${v.toLowerCase()}`}
          />
        )
      }
      right={
        add && <NavButton icon="plus" label={add[0]} onClick={() => setAdded((n) => n + 1)} testId={add[1]} />
      }
    >
      <PlaceContext.Provider value="embedded">
        <div key={tab} className="tabbody" style={{ "--turn": turn } as CSSProperties}>
          {tab === "Machines" && <MachinesScreen adding={adding} addPress={added} on={id} />}
          {tab === "Agents" && <AgentsScreen on={id} />}
          {tab === "Connections" && <ConnectionsScreen addPress={added} on={id} />}
        </div>
      </PlaceContext.Provider>
    </Page>
  );
}
