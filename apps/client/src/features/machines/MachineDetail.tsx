import type { MachineVm, ThreadVm } from "@app/client";
import { LiveScreen, Toggle } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useWide } from "../../hooks/useWide.ts";
import { minutesLeft } from "../../lib/format.ts";
import { harnessName } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { FaceOf } from "./FaceOf.tsx";
import { MachineAbout } from "./MachineAbout.tsx";
import { WaitingMachine } from "./WaitingMachine.tsx";

export function MachineDetail({ m, working }: { m: MachineVm; working: ThreadVm[] }) {
  const c = useClient();
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), [m.id]);
  const now = useNow(30000);
  const wide = useWide();
  const { projects } = useProjects();
  const projectName = (id: string) => projects.find((p) => p.id === id)?.name ?? "";
  const leases = (creds.data?.credentials ?? []).flatMap((cr) =>
    cr.leases
      .filter((l) => l.machineName === m.name && Number(l.expiresMs) > now)
      .map((l) => ({ name: cr.name, l })),
  );
  const [confirm, setConfirm] = useState(false);
  if (m.status === "pending") return <WaitingMachine machine={m} />;
  const setAccess = async (env: string, harnesses: string[]) => {
    try {
      await c.request("machineDecide", { machine: m.id, decision: "update", env, harnesses });
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const outside = wide ? "Run outside the sandbox" : "Run Outside the Sandbox";
  const setHostScripts = async (on: boolean) => {
    try {
      await c.request("machineDecide", {
        machine: m.id,
        decision: "update",
        env: m.env,
        harnesses: [],
        hostScripts: on,
      });
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const runsThreads = m.role !== "coordinator";
  // A computer that stops running threads keeps the coordinators it hosts and hands its runs to the others.
  const setRunsThreads = async (on: boolean) => {
    try {
      await c.request("machineDecide", {
        machine: m.id,
        decision: "update",
        env: m.env,
        harnesses: m.harnesses,
        hostScripts: m.hostScripts,
        role: on ? (m.desktops ? "computer" : "code") : "coordinator",
      });
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const hosted = projects.filter((p) => m.hostedProjects.includes(p.id));
  return (
    <div className="mdet-grid" data-testid="machine-detail">
      <div className="col" style={{ gap: 14 }}>
        {working.length > 0 ? (
          <FaceOf threads={working} none={<LiveScreen live={false} placeholder="No screen" />} />
        ) : (
          <LiveScreen live={false} placeholder={m.online ? "Idle" : "Asleep"} />
        )}
        {working.length > 0 && (
          <Grp head="Working on">
            {working.map((w) => (
              <MCell
                key={w.id}
                label={w.title}
                value={projectName(w.project)}
                onClick={() => navigate(`/t/${w.id}`)}
              />
            ))}
          </Grp>
        )}
        <MachineAbout id={m.id} />
      </div>
      <div className="col" style={{ gap: 14 }}>
        <Grp head="Access">
          <MCell
            label="Runs Threads"
            right={<Toggle on={runsThreads} label="Runs Threads" onChange={(v) => void setRunsThreads(v)} />}
          />
          <MCell
            label="Environment"
            right={
              <Popup
                label="Environment"
                value={m.env}
                onChange={(e) => setAccess(e, m.harnesses)}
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
            label="Agents"
            value={m.harnesses
              .filter((h) => h !== "script")
              .map((h) => harnessName[h] ?? h)
              .join(", ")}
          />
        </Grp>
        {hosted.length > 0 && (
          <Grp head="Coordinator For" testId="machine-hosts">
            {hosted.map((p) => (
              <MCell key={p.id} label={p.name} onClick={() => navigate(`/p/${p.id}/coordinator`)} />
            ))}
          </Grp>
        )}
        {leases.length > 0 && (
          <Grp head="Leased now">
            {leases.map(({ name, l }) => (
              <MCell
                key={`${name}:${l.run}`}
                label={name}
                mono
                value={minutesLeft(Number(l.expiresMs), now)}
              />
            ))}
          </Grp>
        )}
        <Grp head="Scripts">
          <MCell
            label="Sandbox"
            value={m.sandbox ? "Available" : "Not on this computer"}
            testId="machine-sandbox"
          />
          <MCell
            label={outside}
            right={<Toggle on={m.hostScripts} label={outside} onChange={(v) => void setHostScripts(v)} />}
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
