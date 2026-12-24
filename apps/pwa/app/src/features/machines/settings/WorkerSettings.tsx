import type { Machine, MachineSettingsSchema } from "@app/protocol";
import { Row, Rows } from "@app/ui";
import type { MessageInitShape } from "@bufbuild/protobuf";
import { Popup } from "../../../components/form/Popup.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { toast } from "../../../lib/toast.ts";
import { EditorRow } from "./EditorRow.tsx";
import { SettingCell } from "./SettingCell.tsx";
import { idleName, idleTimes, standing, values } from "./settingRow.ts";

export type Change = MessageInitShape<typeof MachineSettingsSchema>;

export function WorkerSettings({ m, reload }: { m: Machine; reload: () => void }) {
  const c = useClient();
  if (m.role === "capability") return null;
  if (!m.settings)
    return (
      <Rows head="Settings" testId="machine-settings">
        <Row label="After its next update" value={<span className="num">{m.version || "Unknown"}</span>} />
      </Rows>
    );
  const send = async (settings: Change) => {
    await c.request("machineDecide", { machine: m.id, decision: "update", settings });
    reload();
  };
  const set = (settings: Change) => void send(settings).catch((e: Error) => toast(e.message));
  return (
    <Rows head="Settings" testId="machine-settings">
      <EditorRow m={m} send={send} set={set} />
      <IdleRow m={m} set={set} />
      {m.settings.locked && <Row label="Locked on the machine itself" testId="setting-locked" />}
    </Rows>
  );
}

function IdleRow({ m, set }: { m: Machine; set: (s: Change) => void }) {
  const { chosen, applied } = values(m, "idle");
  const row = standing(m, "idle");
  const label = "Close idle sessions";
  return (
    <SettingCell
      label={label}
      standing={row}
      error={m.settings?.errors.idle}
      value={idleName(Number(applied))}
      testId="setting-idle"
      control={
        <Popup
          label={row === "applying" ? `${label}, on its way` : label}
          value={String(chosen ?? applied)}
          options={idleTimes.map((t) => ({ value: String(t), label: idleName(t) }))}
          onChange={(t) => set({ idleMinutes: Number(t) })}
          testId="setting-idle-pick"
        />
      }
    />
  );
}
