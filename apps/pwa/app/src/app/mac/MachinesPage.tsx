import type { MachineVm } from "@app/client";
import { Icon } from "@app/ui";
import { useState } from "react";
import { Seg } from "../../components/chrome/Seg.tsx";
import { ConnectionsScreen } from "../../features/connections/index.ts";
import { DesktopGrid } from "../../features/desktops/index.ts";
import { MachinesScreen } from "../../features/machines/index.ts";
import { AgentsScreen } from "../../features/settings/index.ts";
import { PlaceContext } from "../../hooks/usePlace.ts";
import { match, navigate } from "../../lib/router.ts";

const tabs = ["Machines", "Agents", "Connections"] as const;
const screenGroup = (m: MachineVm) => <DesktopGrid m={m} />;
type Tab = (typeof tabs)[number];

// Machines in the main column, as the Mac has it: Machines / Agents / Connections on the toolbar line, the plus at the
// window's edge, the tab under it. A machine, an agent or a connection opens as a page of its own, with Back.
export function MachinesPage({ path }: { path: string }) {
  const [adding, setAdding] = useState(0);
  const tab: Tab = path.startsWith("/machines/agents")
    ? "Agents"
    : path.startsWith("/machines/connections")
      ? "Connections"
      : "Machines";
  const agent = match("/machines/agents/:id", path)?.id;
  const conn = match("/machines/connections/:name", path)?.name;
  const machine = tab === "Machines" ? match("/machines/:id", path)?.id : undefined;
  if (machine && machine !== "new")
    return <MachinesScreen key={machine} id={machine} screens={screenGroup} />;
  if (agent) return <AgentsScreen id={agent} />;
  if (conn) return <ConnectionsScreen sel={conn} />;
  return (
    <div className="mpage" data-testid="machines-page">
      <div className="tbar">
        <span className="tl" />
        <span className="tt">
          <span className="mtabs">
            <Seg
              options={tabs}
              value={tab}
              onChange={(v) =>
                navigate(v === "Machines" ? "/machines" : `/machines/${v.toLowerCase()}`, true)
              }
              testIds={(v) => `machines-tab-${v.toLowerCase()}`}
            />
          </span>
        </span>
        <span className="tr">
          {tab !== "Agents" && (
            <button
              type="button"
              className="gbtn glass"
              aria-label={tab === "Machines" ? "Add a Machine" : "Add Connection"}
              title={tab === "Machines" ? "Add a Machine" : "Add Connection"}
              onClick={() => setAdding((n) => n + 1)}
              data-testid={tab === "Machines" ? "add-machine" : "add-connection"}
            >
              <Icon name="plus" size="s" />
            </button>
          )}
        </span>
      </div>
      <div className="mpage-body">
        <PlaceContext.Provider value="embedded">
          {tab === "Machines" && <MachinesScreen adding={path === "/machines/new"} addPress={adding} />}
          {tab === "Agents" && <AgentsScreen />}
          {tab === "Connections" && <ConnectionsScreen adding={adding} />}
        </PlaceContext.Provider>
      </div>
    </div>
  );
}
