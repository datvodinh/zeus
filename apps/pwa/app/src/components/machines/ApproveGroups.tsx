import { Icon, Segmented, Toggle } from "@app/ui";
import type { Approve } from "../../hooks/useApprove.ts";
import { systemName } from "../../lib/names.ts";
import { Grp } from "../form/Grp.tsx";
import { MCell } from "../form/MCell.tsx";
import { ApproveAgents } from "./ApproveAgents.tsx";
import { ApproveCount } from "./ApproveCount.tsx";

const envs = ["dev", "staging", "prod"];

/** A computer that asks to join: its name and system, its environment, and one row that opens its agents. */
export function ApproveGroups({ approve }: { approve: Approve }) {
  const m = approve.machine;
  if (!m) return null;
  if (approve.agents) return <ApproveAgents approve={approve} />;
  // A computer that runs coordinators only has no environment or agents to choose.
  const dim = approve.threads ? undefined : ({ opacity: 0.4, pointerEvents: "none" } as const);
  return (
    <div className="col" style={{ gap: 22 }} data-testid="approve-machine">
      <div className="mgrp">
        <div className="askcell">
          <b>{m.name}</b>
          <span>{[systemName(m.os), m.arch].filter(Boolean).join(" · ")}</span>
        </div>
        <MCell
          label="Runs Threads"
          right={<Toggle on={approve.threads} label="Runs Threads" onChange={approve.setThreads} />}
        />
      </div>
      <div className="formseg" style={dim}>
        <div className="mh">Environment</div>
        <Segmented
          options={["Dev", "Staging", "Prod"]}
          selected={Math.max(0, envs.indexOf(approve.env))}
          onSelect={(i) => approve.setEnv(envs[i] ?? "dev")}
          label="Environment"
        />
      </div>
      <div style={dim}>
        <Grp>
          <MCell
            label="Agents"
            onClick={() => approve.setAgents(true)}
            testId="approve-agents"
            right={
              <span className="v row" style={{ gap: 8 }}>
                <ApproveCount
                  on={approve.offered.filter((h) => approve.on.includes(h)).length}
                  of={approve.offered.length}
                />
                <Icon name="chevR" size="s" />
              </span>
            }
          />
        </Grp>
      </div>
    </div>
  );
}
