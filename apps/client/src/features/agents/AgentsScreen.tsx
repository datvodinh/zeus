import type { Agent, Settings } from "@app/protocol";
import { useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Mg } from "../../components/chrome/Mg.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { modelName, useModelNames } from "../../hooks/useModels.ts";
import { useWide } from "../../hooks/useWide.ts";
import { harnessName } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { AddAgentSheet } from "./AddAgentSheet.tsx";
import { AgentDetail } from "./AgentDetail.tsx";
import { CoordinatorDetail } from "./CoordinatorDetail.tsx";

// Agents: the coordinator's hosts (drag to reorder, failover toggles), each agent's setup, usage and Dev rules,
// and the Add an Agent sheet.
export function AgentsScreen({ id }: { id?: string }) {
  const agents = useLoad((c) => c.call("agentList", {}, "agents"), []);
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const [add, setAdd] = useState(false);
  const wide = useWide();
  const list = agents.data?.agents ?? [];
  const sel = id && id !== "coordinator" ? list.find((a) => a.id === id) : undefined;
  const showCoord = id === "coordinator" || (!id && wide);
  const host = settings.data?.coordinatorHosts[0];
  useModelNames([
    ...list.map((a) => a.harness),
    ...(settings.data?.coordinatorHosts ?? []).map((h) => h.harness),
  ]);
  const detailOpen = !!sel || showCoord;
  const addSheet = add && (
    <AddAgentSheet
      onClose={() => setAdd(false)}
      onSaved={(a) => {
        setAdd(false);
        agents.reload();
        toast(`${harnessName[a.harness] ?? a.harness} added`);
        navigate(`/agents/${a.id}`);
      }}
    />
  );
  // Phone: one page with the coordinator's hosts, then the agents (iPhone board).
  if (!wide && !id)
    return (
      <>
        <Tbar
          large
          title="Agents"
          left={<Back to="/settings" label="Settings" />}
          right={<Gb icon="plus" label="Add Agent" onClick={() => setAdd(true)} testId="add-agent" />}
        />
        <div className="col vs" style={{ paddingBottom: 120 }}>
          {settings.data && (
            <CoordinatorDetail settings={settings.data} agents={list} onChanged={settings.reload} />
          )}
          {list.length > 0 && (
            <div style={{ padding: "0 16px" }}>
              <Grp head="Agents" testId="agent-list">
                {list.map((a) => (
                  <MCell
                    key={a.id}
                    label={harnessName[a.harness] ?? a.harness}
                    value={modelName(a.model)}
                    onClick={() => navigate(`/agents/${a.id}`)}
                    testId="agent-row"
                  />
                ))}
              </Grp>
            </div>
          )}
        </div>
        {addSheet}
      </>
    );
  return (
    <>
      <Tbar
        title={
          !wide && sel
            ? (harnessName[sel.harness] ?? sel.harness)
            : !wide && id === "coordinator"
              ? "Coordinator"
              : "Agents"
        }
        left={!wide && id && <Back to="/agents" />}
        right={
          <Mg
            items={[
              {
                icon: "plus",
                label: "Add Agent",
                show: wide,
                onClick: () => setAdd(true),
                testId: "add-agent",
              },
            ]}
          />
        }
      />
      <div className="mcols">
        <div
          className={`mlist ${id && !wide ? "hide-mob" : ""}`}
          style={{ width: 280 }}
          data-testid="agent-list"
        >
          <button
            type="button"
            className={`mrow ${showCoord ? "on" : ""}`}
            style={{ alignItems: "center", width: "100%", textAlign: "left" }}
            onClick={() => navigate("/agents/coordinator")}
          >
            <span className="col">
              <b>Coordinator</b>
              <small>
                {host ? `${harnessName[host.harness] ?? host.harness} · ${modelName(host.model)}` : ""}
              </small>
            </span>
          </button>
          <div className="mh" style={{ padding: "14px 10px 4px", fontSize: 11 }}>
            Agents
          </div>
          {list.map((a) => (
            <button
              type="button"
              key={a.id}
              className={`mrow ${sel?.id === a.id ? "on" : ""}`}
              style={{ alignItems: "center", width: "100%", textAlign: "left" }}
              onClick={() => navigate(`/agents/${a.id}`)}
              data-testid="agent-row"
            >
              <span className="col" style={{ minWidth: 0 }}>
                <b>{harnessName[a.harness] ?? a.harness}</b>
                <small>{modelName(a.model)}</small>
              </span>
            </button>
          ))}
        </div>
        {detailOpen && (
          <div className="mdet">
            {sel ? (
              <AgentDetail a={sel} onChanged={agents.reload} />
            ) : (
              settings.data && (
                <CoordinatorDetail settings={settings.data} agents={list} onChanged={settings.reload} />
              )
            )}
          </div>
        )}
      </div>
      {addSheet}
    </>
  );
}
