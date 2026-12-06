import type { Settings } from "@app/protocol";
import { useState } from "react";
import { Back } from "../../../components/chrome/Back.tsx";
import { Grp } from "../../../components/form/Grp.tsx";
import { MCell } from "../../../components/form/MCell.tsx";
import { useLoad } from "../../../hooks/useClient.ts";
import { modelName, useModelNames } from "../../../hooks/useModels.ts";
import { harnessName } from "../../../lib/names.ts";
import { navigate } from "../../../lib/router.ts";
import { toast } from "../../../lib/toast.ts";
import { AddAgentSheet } from "./AddAgentSheet.tsx";
import { AgentDetail } from "./AgentDetail.tsx";
import { CoordinatorDetail } from "./CoordinatorDetail.tsx";

/**
 * Settings > Agents: the coordinator's hosts (drag to reorder, failover switches), then the agents. With an id it is
 * that agent's setup, usage and Dev rules.
 */
export function Agents({ s, id, reload }: { s: Settings; id?: string; reload: () => void }) {
  const agents = useLoad((c) => c.call("agentList", {}, "agents"), []);
  const [add, setAdd] = useState(false);
  const list = agents.data?.agents ?? [];
  useModelNames([...list.map((a) => a.harness), ...s.coordinatorHosts.map((h) => h.harness)]);
  if (id) {
    const sel = list.find((a) => a.id === id);
    if (!sel) return null;
    return (
      <>
        <div className="row" style={{ gap: 10, alignItems: "center" }}>
          <span className="wide-only">
            <Back to="/settings/agents" label="Agents" />
          </span>
          <b style={{ fontSize: 15 }} data-testid="agent-name">
            {harnessName[sel.harness] ?? sel.harness}
          </b>
        </div>
        <AgentDetail a={sel} onChanged={agents.reload} />
      </>
    );
  }
  return (
    <>
      <CoordinatorDetail settings={s} agents={list} onChanged={reload} />
      <Grp head="Agents" testId="agent-list">
        {list.map((a) => (
          <MCell
            key={a.id}
            label={harnessName[a.harness] ?? a.harness}
            value={modelName(a.model)}
            onClick={() => navigate(`/settings/agents/${a.id}`)}
            testId="agent-row"
          />
        ))}
        <MCell
          label={<span style={{ color: "var(--l1)" }}>Add Agent…</span>}
          onClick={() => setAdd(true)}
          testId="add-agent"
        />
      </Grp>
      {add && (
        <AddAgentSheet
          onClose={() => setAdd(false)}
          onSaved={(a) => {
            setAdd(false);
            agents.reload();
            toast(`${harnessName[a.harness] ?? a.harness} added`);
            navigate(`/settings/agents/${a.id}`);
          }}
        />
      )}
    </>
  );
}
