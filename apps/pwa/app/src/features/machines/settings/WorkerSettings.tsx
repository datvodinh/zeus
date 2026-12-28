import type { Machine, MachineSettingsSchema } from "@app/protocol";
import { Row, Rows } from "@app/ui";
import type { MessageInitShape } from "@bufbuild/protobuf";
import { useClient } from "../../../hooks/useClient.ts";
import { navigate } from "../../../lib/router.ts";
import { toast } from "../../../lib/toast.ts";
import { machinePath } from "../../../lib/window/desktop.ts";
import { Checkouts } from "./Checkouts.tsx";
import { EditorRow } from "./EditorRow.tsx";

export type Change = MessageInitShape<typeof MachineSettingsSchema>;

export function WorkerSettings({ m, reload }: { m: Machine; reload: () => void }) {
  const c = useClient();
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
    <>
      <Rows testId="machine-settings">
        <EditorRow m={m} send={send} set={set} />
        {m.editor && m.online && (
          <Row
            label="Open VS Code"
            className="lone"
            onClick={() => navigate(`${machinePath(m.id)}/editor`)}
            testId="open-editor"
          />
        )}
        {m.settings.locked && <Row label="Locked on the machine itself" testId="setting-locked" />}
      </Rows>
      <Checkouts m={m} send={send} set={set} />
    </>
  );
}
