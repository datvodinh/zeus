import type { MachineVm } from "@app/client";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { clock, dayTime } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";

function callResult(status: string, rows: number): string {
  if (status === "ok") return `Succeeded · ${rows} ${rows === 1 ? "row" : "rows"}`;
  if (status === "denied") return "Denied";
  if (status === "running") return "Running";
  return "Failed";
}

/** A capability node: its commands, recent calls and access; no screen. */
export function NodeDetail({ m }: { m: MachineVm }) {
  const c = useClient();
  const now = useNow(15000);
  const calls = useLoad((c) => c.call("nodeCalls", { machine: m.id }, "nodeCalls"), [m.id, now]);
  const { projects } = useProjects();
  const allowed = projects.filter((p) => p.machines.length === 0 || p.machines.includes(m.name));
  const [confirm, setConfirm] = useState(false);
  const setEnv = async (env: string) => {
    try {
      await c.request("machineDecide", { machine: m.id, decision: "update", env, harnesses: m.harnesses });
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const recent = calls.data?.calls ?? [];
  return (
    <div className="mdet-grid" data-testid="node-detail">
      <div className="col" style={{ gap: 14 }}>
        <Grp head="Commands">
          {m.commands.map((cmd) => (
            <MCell
              key={cmd.name}
              label={cmd.signature}
              mono
              value={cmd.write ? "Write" : "Read"}
              testId="node-command"
            />
          ))}
        </Grp>
        {recent.length > 0 && (
          <Grp head="Recent calls">
            {recent.map((r) => (
              <MCell
                key={r.id}
                label={`${new Date(Number(r.atMs)).toDateString() === new Date(now).toDateString() ? clock(Number(r.atMs)) : dayTime(Number(r.atMs), now)} · ${r.threadTitle}`}
                value={callResult(r.status, r.rows)}
                onClick={r.thread ? () => navigate(`/t/${r.thread}`) : undefined}
                testId="node-call"
              />
            ))}
          </Grp>
        )}
      </div>
      <div className="col" style={{ gap: 14 }}>
        <Grp head="Access">
          <MCell
            label="Environment"
            right={
              <Popup
                label="Environment"
                value={m.env}
                onChange={(e) => void setEnv(e)}
                options={[
                  { value: "dev", label: "Dev" },
                  { value: "staging", label: "Staging" },
                  { value: "prod", label: "Prod" },
                ]}
                testId="machine-env"
              />
            }
          />
          <MCell
            label="Projects"
            value={
              allowed.length === projects.length
                ? "All projects"
                : allowed.map((p) => p.name).join(", ") || "None"
            }
          />
        </Grp>
        <div className="row" style={{ gap: 8 }}>
          {confirm ? (
            <>
              <button
                type="button"
                className="mbtn dest"
                onClick={() =>
                  void c
                    .request("machineDecide", { machine: m.id, decision: "revoke", env: "", harnesses: [] })
                    .then(() => navigate("/machines"))
                }
                data-testid="remove-confirm"
              >
                Remove {m.name}
              </button>
              <button type="button" className="mbtn" onClick={() => setConfirm(false)}>
                Cancel
              </button>
            </>
          ) : (
            <button type="button" className="mbtn dest" onClick={() => setConfirm(true)} data-testid="remove">
              Remove…
            </button>
          )}
        </div>
      </div>
    </div>
  );
}
