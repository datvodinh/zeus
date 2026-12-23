import { type MachineVm, phrase } from "@app/client";
import { Icon, Row, Rows } from "@app/ui";
import { useState } from "react";
import { RestoreSheet } from "../../../components/backup/RestoreSheet.tsx";
import { Popup } from "../../../components/form/Popup.tsx";
import { backupTime } from "../../../lib/backup.ts";
import { systemName } from "../../../lib/names.ts";
import { Integration } from "./Integration.tsx";
import { useCoordinator } from "./useCoordinator.ts";

const system = (m: MachineVm) => [systemName(m.os), m.arch].filter(Boolean).join(", ");

export function RunsOn({ project }: { project: string }) {
  const at = useCoordinator(project);
  const { p, now, others, lost, restores, going, backup } = at;
  const [to, setTo] = useState<MachineVm>();
  const pick = (m: MachineVm) => (restores ? setTo(m) : void at.move(m));
  const here = (
    <Row
      label={now?.name ?? (lost || "None")}
      sub={<span data-testid="coordinator-state">{at.state}</span>}
      right={now && !restores && <Icon name="check" size={16} weight={2.5} />}
      testId="coordinator-now"
    />
  );
  const rest = others.map((m) => (
    <Row
      key={m.id}
      label={m.name}
      sub={m.online ? system(m) : "Offline"}
      value={going === m.id ? (restores ? "Restoring" : "Moving") : undefined}
      disabled={at.isOff(m)}
      onClick={() => pick(m)}
    />
  ));
  const apart = restores || !now || !!lost;
  return (
    <>
      {apart ? (
        <>
          <Rows>{here}</Rows>
          {others.length > 0 && !lost && (
            <Rows head={restores ? "Restore to" : "Run it on"} testId="coordinator-move">
              {rest}
            </Rows>
          )}
        </>
      ) : (
        <Rows testId="coordinator-move">
          {here}
          {rest}
        </Rows>
      )}
      {((now && !p?.standbyFor && others.length > 0) || !!p?.stateUnpushed || at.backsUp) && (
        <Rows>
          {now && !p?.standbyFor && others.length > 0 && (
            <Row
              label="Takes over if it is off"
              right={
                <Popup
                  label="Takes over if it is off"
                  value={p?.coordinatorStandby ?? ""}
                  onChange={at.setStandby}
                  options={[
                    { value: "", label: "No one" },
                    ...others.map((m) => ({ value: m.id, label: m.name })),
                  ]}
                  testId="coordinator-standby"
                />
              }
              testId="coordinator-standby-row"
            />
          )}
          {!!p?.stateUnpushed && (
            <Row
              label="Not pushed yet"
              value={p.stateUnpushed === 1 ? "1 change" : `${p.stateUnpushed} changes`}
              testId="state-unpushed"
            />
          )}
          {at.backsUp && (
            <Row
              label="Backup"
              value={backup?.atMs ? backupTime(Number(backup.atMs)) : "Waiting"}
              testId="coordinator-backup"
            />
          )}
        </Rows>
      )}
      {p?.repository && <Integration project={project} />}
      {to && backup && (
        <RestoreSheet
          opens={(words) => phrase.opens(words, project, backup.sealedKey)}
          restore={(words) => at.restore(to, words)}
          onClose={() => setTo(undefined)}
        />
      )}
    </>
  );
}
