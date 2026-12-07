import { type MachineVm, phrase } from "@app/client";
import { StatusMark } from "@app/ui";
import { useState } from "react";
import { RestoreSheet } from "../../components/backup/RestoreSheet.tsx";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useBackups } from "../../hooks/useBackups.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { backupTime } from "../../lib/backup.ts";
import { systemName } from "../../lib/names.ts";
import { toast } from "../../lib/toast.ts";
import { IntegrationGroup } from "./IntegrationGroup.tsx";

const system = (m: MachineVm) => [systemName(m.os), m.arch].filter(Boolean).join(" · ");

/**
 * A project's page, opened from its capsule on the chat's bar: the coordinator's computer and its state, the project's
 * environment, the computers it can move to, and its standby.
 */
export function CoordinatorScreen({ project }: { project: string }) {
  const c = useClient();
  const { projects, reload } = useProjects();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  // project.changed comes on the projects stream: what waits to be pushed, as it changes.
  useView(["projects"], () => 0);
  const [moving, setMoving] = useState("");
  const saved = useBackups();
  const backup = saved.backups.find((b) => b.project === project);
  // The computer a restore was asked onto: the phrase is entered next.
  const [restoreTo, setRestoreTo] = useState<MachineVm>();
  const p = projects.find((x) => x.id === project);
  const now = fleet.machines.find((m) => m.id === p?.coordinatorMachine);
  const others = fleet.machines.filter((m) => m.status === "approved" && m.canHost && m.id !== now?.id);
  const update = (change: { coordinatorMachine?: string; coordinatorStandby?: string; env?: string }) =>
    p
      ? c.request("projectUpdate", {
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
          ...change,
        })
      : Promise.resolve();
  const move = async (to: MachineVm) => {
    if (!p || moving) return;
    setMoving(to.id);
    try {
      await update({ coordinatorMachine: to.id });
      reload();
    } catch (e) {
      toast((e as Error).message);
    } finally {
      setMoving("");
    }
  };
  // The standby holds a copy and takes over by itself; "none" turns it off.
  const setStandby = async (id: string) => {
    try {
      await update({ coordinatorStandby: id || "none" });
      reload();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  // While the project runs on its standby, the computer it goes back to.
  const home = fleet.machines.find((m) => m.id === p?.standbyFor);
  // While it is restored from its backup, the computer that will run it: the page can be left and found so again.
  const restoring =
    p?.coordinatorState === "restoring" ? fleet.machines.find((m) => m.id === p.restoringOn) : undefined;
  // A project moves from a computer that is on (its history is there) to one that is on.
  const stuck = !!now && !now.online;
  // Its computer is away or gone and there is a backup: the other computers restore it instead of taking a move.
  const gone = !!p?.coordinatorMachine && !now?.online;
  const restores = gone && !!backup?.atMs && !p.standbyFor;
  // The data key is opened with the phrase here and sealed for the computer that restores; the broker sees neither.
  const restore = async (words: string) => {
    if (!backup || !restoreTo) return;
    setMoving(restoreTo.id);
    try {
      const box = await c.call("backupBox", { machine: restoreTo.id }, "boxKey");
      const key = phrase.restoreKey(words, project, restoreTo.id, backup.sealedKey, box.key);
      await c.request("backupRestore", { project, machine: restoreTo.id, key });
      reload();
      saved.reload();
    } finally {
      setMoving("");
    }
  };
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
                    <StatusMark kind={restoring ? "spinner" : now.online ? "idle" : "off"} />
                    {restoring
                      ? `Restoring on ${restoring.name}`
                      : !now.online
                        ? "Offline"
                        : home
                          ? `Until ${home.name} is back`
                          : "Online"}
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
          {p && (
            <Grp head="Project">
              <MCell
                label="Environment"
                right={
                  <Popup
                    label="Environment"
                    value={p.env || "dev"}
                    onChange={(env) =>
                      void update({ env })
                        .then(reload)
                        .catch((e: Error) => toast(e.message))
                    }
                    options={[
                      { value: "dev", label: "Dev" },
                      { value: "staging", label: "Staging" },
                      { value: "prod", label: "Production" },
                    ]}
                    testId="project-env"
                  />
                }
              />
            </Grp>
          )}
          {others.length > 0 && (
            <Grp head={restores ? "Restore To" : "Move To"} testId="coordinator-move">
              {others.map((m) => {
                const going = moving || restoring?.id || "";
                const off = (stuck && !restores) || !m.online || (!!going && going !== m.id);
                return (
                  <button
                    type="button"
                    key={m.id}
                    className="mcell"
                    disabled={off}
                    onClick={() => (restores ? setRestoreTo(m) : void move(m))}
                    style={{ width: "100%", textAlign: "left", minHeight: 64, opacity: off ? 0.4 : 1 }}
                  >
                    <span className="col" style={{ minWidth: 0, gap: 2 }}>
                      <span>{m.name}</span>
                      <small className="l2">{system(m)}</small>
                    </span>
                    <span className="v">
                      {going === m.id ? (restores ? "Restoring…" : "Moving…") : m.online ? "" : "Offline"}
                    </span>
                  </button>
                );
              })}
            </Grp>
          )}
          {now && !p?.standbyFor && others.length > 0 && (
            <Grp>
              <MCell
                label="Standby"
                testId="coordinator-standby-row"
                right={
                  <Popup
                    label="Standby"
                    value={p?.coordinatorStandby ?? ""}
                    onChange={(id) => void setStandby(id)}
                    options={[
                      { value: "", label: "Off" },
                      ...others.map((m) => ({ value: m.id, label: m.name })),
                    ]}
                    testId="coordinator-standby"
                  />
                }
              />
            </Grp>
          )}
          {p?.repository && <IntegrationGroup project={project} />}
          {!!p?.stateUnpushed && (
            <Grp>
              <MCell
                label="Not pushed yet"
                value={p.stateUnpushed === 1 ? "1 change" : `${p.stateUnpushed} changes`}
                testId="state-unpushed"
              />
            </Grp>
          )}
          {saved.on && (
            <Grp>
              <MCell
                label="Backup"
                testId="coordinator-backup"
                value={backup?.atMs ? backupTime(Number(backup.atMs)) : "Waiting"}
              />
            </Grp>
          )}
        </div>
      </div>
      {restoreTo && backup && (
        <RestoreSheet
          opens={(words) => phrase.opens(words, project, backup.sealedKey)}
          restore={restore}
          onClose={() => setRestoreTo(undefined)}
        />
      )}
    </>
  );
}
