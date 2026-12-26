import type { Machine, MachineSettingsSchema } from "@app/protocol";
import { Toggle } from "@app/ui";
import type { MessageInitShape } from "@bufbuild/protobuf";
import { Grp } from "../../../components/form/Grp.tsx";
import { MCell } from "../../../components/form/MCell.tsx";
import { Popup } from "../../../components/form/Popup.tsx";
import { useMachineRow } from "../../../components/machines/useMachineRow.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { toast } from "../../../lib/toast.ts";
import { Checkouts } from "./Checkouts.tsx";
import { EditorRow } from "./EditorRow.tsx";
import { RemoteRow } from "./RemoteRow.tsx";
import { SettingCell } from "./SettingCell.tsx";
import { idleName, idleTimes, standing, values } from "./settingRow.ts";

export type Change = MessageInitShape<typeof MachineSettingsSchema>;

/** What you set for a worker here, in place of its daemon's flags. The rows show what the worker says holds. */
export function WorkerSettings({ id }: { id: string }) {
  const c = useClient();
  const { m, reload } = useMachineRow(id);
  if (!m || m.role === "capability") return null;
  if (!m.settings)
    return (
      <Grp head="Settings" testId="machine-settings">
        <MCell label="After its next update" value={<span className="mono">{m.version || "Unknown"}</span>} />
      </Grp>
    );
  const send = async (settings: Change) => {
    await c.request("machineDecide", { machine: id, decision: "update", settings });
    reload();
  };
  const set = (settings: Change) => void send(settings).catch((e: Error) => toast(e.message));
  return (
    <>
      <Grp head="Settings" testId="machine-settings">
        <EditorRow m={m} send={send} set={set} />
        <DesktopsRow m={m} set={set} />
        <RemoteRow m={m} />
        <IdleRow m={m} set={set} />
        {m.settings.locked && <MCell label="Locked on this computer" testId="setting-locked" />}
      </Grp>
      <Checkouts m={m} send={send} set={set} />
    </>
  );
}

function DesktopsRow({ m, set }: { m: Machine; set: (s: Change) => void }) {
  // A daemon that takes other settings and is too old for this one says nothing of it.
  if (m.settings?.applied?.desktops === undefined) return null;
  const { chosen, applied } = values(m, "desktops");
  const row = standing(m, "desktops");
  const mine = row !== "local" && row !== "locked";
  if (mine && !m.settings.desktopsFound && !chosen)
    return <MCell label="Agent Desktops" value="Not installed" testId="setting-desktops" />;
  return (
    <SettingCell
      label="Agent Desktops"
      standing={row}
      error={m.settings.errors.desktops}
      value={applied ? "On" : "Off"}
      testId="setting-desktops"
      control={
        <Toggle
          on={Boolean(chosen ?? applied)}
          label="Agent Desktops"
          onChange={(desktops) => set({ desktops })}
        />
      }
    />
  );
}

function IdleRow({ m, set }: { m: Machine; set: (s: Change) => void }) {
  const { chosen, applied } = values(m, "idle");
  const now = String(chosen ?? applied);
  return (
    <SettingCell
      label="Close Idle Sessions"
      standing={standing(m, "idle")}
      error={m.settings?.errors.idle}
      value={idleName(Number(applied))}
      testId="setting-idle"
      control={
        <Popup
          label="Close Idle Sessions"
          value={now}
          options={idleTimes.map((t) => ({ value: String(t), label: idleName(t) }))}
          onChange={(t) => set({ idleMinutes: Number(t) })}
          testId="setting-idle-pick"
        />
      }
    />
  );
}
