import type { MachineVm } from "@app/client";
import { Icon } from "@app/ui";
import { useState } from "react";
import { Seg } from "../../components/chrome/Seg.tsx";
import { CredentialsScreen } from "../../features/credentials/index.ts";
import { DesktopGrid } from "../../features/desktops/index.ts";
import { MachinesScreen } from "../../features/machines/index.ts";
import { AgentsScreen } from "../../features/settings/index.ts";
import { PlaceContext } from "../../hooks/usePlace.ts";
import { match, navigate } from "../../lib/router.ts";

const tabs = ["Machines", "Agents", "Credentials"] as const;
const screenGroup = (m: MachineVm) => <DesktopGrid m={m} />;
type Tab = (typeof tabs)[number];

/**
 * Machines in the main column, as the Mac has it: the native segmented control Machines / Agents / Credentials on
 * the toolbar line with the plus at the window's edge, the tab under it in the reading column. A machine, an agent or a
 * credential opens as a page of its own over it, with its back button.
 */
export function MachinesPage({ path }: { path: string }) {
  const [adding, setAdding] = useState(0);
  const tab: Tab = path.startsWith("/machines/agents")
    ? "Agents"
    : path.startsWith("/machines/credentials")
      ? "Credentials"
      : "Machines";
  const agent = match("/machines/agents/:id", path)?.id;
  const cred = match("/machines/credentials/:key", path)?.key;
  const machine = tab === "Machines" ? match("/machines/:id", path)?.id : undefined;
  if (machine && machine !== "new")
    return <MachinesScreen key={machine} id={machine} screens={screenGroup} />;
  if (agent) return <AgentsScreen id={agent} />;
  if (cred) return <CredentialsScreen sel={cred} />;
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
              aria-label={tab === "Machines" ? "Add a Machine" : "Add a Credential"}
              title={tab === "Machines" ? "Add a Machine" : "Add a Credential"}
              onClick={() => setAdding((n) => n + 1)}
              data-testid={tab === "Machines" ? "add-machine" : "add-credential"}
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
          {tab === "Credentials" && <CredentialsScreen adding={adding} />}
        </PlaceContext.Provider>
      </div>
    </div>
  );
}
