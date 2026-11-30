import type { MachineVm } from "@app/client";
import { StatusMark } from "@app/ui";
import { useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { systemName } from "../../lib/names.ts";
import { toast } from "../../lib/toast.ts";

const system = (m: MachineVm) => [systemName(m.os), m.arch].filter(Boolean).join(" · ");

/** A project's coordinator: the computer it runs on and its state, and the computers it can move to. */
export function CoordinatorScreen({ project }: { project: string }) {
  const c = useClient();
  const { projects, reload } = useProjects();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const [moving, setMoving] = useState("");
  const p = projects.find((x) => x.id === project);
  const now = fleet.machines.find((m) => m.id === p?.coordinatorMachine);
  const others = fleet.machines.filter((m) => m.status === "approved" && m.canHost && m.id !== now?.id);
  const move = async (to: MachineVm) => {
    if (!p || moving) return;
    setMoving(to.id);
    try {
      await c.request("projectUpdate", {
        id: p.id,
        name: p.name,
        instructions: p.instructions,
        repos: p.repos,
        machines: p.machines,
        env: p.env,
        sessionVisibility: p.sessionVisibility,
        icon: p.icon,
        color: p.color,
        avatar: "",
        coordinatorMachine: to.id,
      });
      reload();
    } catch (e) {
      toast((e as Error).message);
    } finally {
      setMoving("");
    }
  };
  // A project moves from a computer that is on (its history is there) to one that is on.
  const stuck = !!now && !now.online;
  return (
    <>
      <Tbar title="Coordinator" sub={p?.name} left={<Back to={`/p/${project}`} label={p?.name} />} />
      <div className="mdet">
        <div className="col" style={{ gap: 22, maxWidth: 576, margin: "0 auto", padding: 16 }}>
          <div className="mgrp" data-testid="coordinator-now">
            {now ? (
              <div className="mcell" style={{ minHeight: 66 }}>
                <span className="col" style={{ minWidth: 0, gap: 2 }}>
                  <b>{now.name}</b>
                  <small className="row l2" style={{ gap: 6 }} data-testid="coordinator-state">
                    <StatusMark kind={now.online ? "idle" : "off"} />
                    {now.online ? "Online" : "Offline"}
                  </small>
                </span>
              </div>
            ) : (
              <div className="mcell" style={{ minHeight: 66 }}>
                <span className="l2" data-testid="coordinator-state">
                  No computer yet
                </span>
              </div>
            )}
          </div>
          {others.length > 0 && (
            <Grp head="Move To" testId="coordinator-move">
              {others.map((m) => {
                const off = stuck || !m.online || (!!moving && moving !== m.id);
                return (
                  <button
                    type="button"
                    key={m.id}
                    className="mcell"
                    disabled={off}
                    onClick={() => void move(m)}
                    style={{ width: "100%", textAlign: "left", minHeight: 64, opacity: off ? 0.4 : 1 }}
                  >
                    <span className="col" style={{ minWidth: 0, gap: 2 }}>
                      <span>{m.name}</span>
                      <small className="l2">{system(m)}</small>
                    </span>
                    <span className="v">{moving === m.id ? "Moving…" : m.online ? "" : "Offline"}</span>
                  </button>
                );
              })}
            </Grp>
          )}
        </div>
      </div>
    </>
  );
}
