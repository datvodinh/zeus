import { type MachineVm, phrase } from "@app/client";
import type { Project } from "@app/protocol";
import { Row, Rows } from "@app/ui";
import { useState } from "react";
import { RestoreSheet } from "../../../components/backup/RestoreSheet.tsx";
import { Popup } from "../../../components/form/Popup.tsx";
import { accessOf, saveAccess } from "../../../components/machines/machineAccess.ts";
import { useClient, useView } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { count } from "../../../lib/format.ts";
import { toast } from "../../../lib/toast.ts";
import { useCoordinator } from "./useCoordinator.ts";

export function Machines({ p }: { p: Project }) {
  const c = useClient();
  const at = useCoordinator(p.id);
  const { reload } = useProjects();
  const { machines } = useView(["fleet"], (x) => x.core.fleet());
  const [to, setTo] = useState<MachineVm>();
  const { now, others, lost, restores, going, backup } = at;
  const runsWords = restores ? "Restore this project here" : "Runs this project";
  const set = (m: MachineVm, word: string) => {
    if (word === "runs") return restores ? setTo(m) : void at.move(m);
    void saveAccess(c, p, word === "always" ? [m.id] : [], word === "ask" ? [m.id] : []).then(
      reload,
      (e: Error) => toast(e.message),
    );
  };
  const optionsOf = (m: MachineVm) => [
    ...(!lost && others.includes(m) ? [{ value: "runs", label: runsWords, disabled: at.isOff(m) }] : []),
    { value: "always", label: "Allowed" },
    ...(accessOf(p, m.id) === "once" ? [{ value: "once", label: "This thread", disabled: true }] : []),
    { value: "ask", label: "Ask me first" },
  ];
  return (
    <>
      <Rows testId="project-access">
        {!now && (
          <Row
            label={lost || "None"}
            sub={<span data-testid="coordinator-state">{at.state}</span>}
            testId="coordinator-now"
          />
        )}
        {machines
          .filter((m) => m.status === "approved" && m.role !== "capability")
          .map((m) =>
            m.id === now?.id ? (
              <Row
                key={m.id}
                label={m.name}
                sub={at.state !== "Online" && <span data-testid="coordinator-state">{at.state}</span>}
                value="Runs this project"
                testId="coordinator-now"
              />
            ) : (
              <Row
                key={m.id}
                label={m.name}
                sub={!m.online && "Offline"}
                testId={`access-${m.id}`}
                right={
                  going === m.id ? (
                    <span className="t2">{restores ? "Restoring" : "Moving here"}</span>
                  ) : (
                    <Popup
                      label={`${m.name} access`}
                      value={accessOf(p, m.id)}
                      options={optionsOf(m)}
                      onChange={(word) => set(m, word)}
                    />
                  )
                }
              />
            ),
          )}
      </Rows>
      {((now && !p.standbyFor && others.length > 0) || !!p.stateUnpushed) && (
        <Rows>
          {now && !p.standbyFor && others.length > 0 && (
            <Row
              label={`If ${now.name} is off`}
              right={
                <Popup
                  label={`If ${now.name} is off`}
                  value={p.coordinatorStandby}
                  onChange={at.setStandby}
                  options={[
                    { value: "", label: "It waits" },
                    ...others.map((m) => ({ value: m.id, label: `Use ${m.name}` })),
                  ]}
                  testId="coordinator-standby"
                />
              }
            />
          )}
          {!!p.stateUnpushed && (
            <Row label="Not pushed yet" value={count(p.stateUnpushed, "change")} testId="state-unpushed" />
          )}
        </Rows>
      )}
      {to && backup && (
        <RestoreSheet
          opens={(words) => phrase.opens(words, p.id, backup.sealedKey)}
          restore={(words) => at.restore(to, words)}
          onClose={() => setTo(undefined)}
        />
      )}
    </>
  );
}
