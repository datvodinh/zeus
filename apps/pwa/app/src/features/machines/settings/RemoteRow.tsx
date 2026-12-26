import type { Machine } from "@app/protocol";
import { Toggle } from "@app/ui";
import { useState } from "react";
import { MCell } from "../../../components/form/MCell.tsx";
import { PasskeySheet } from "../../../components/form/PasskeySheet.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { toast } from "../../../lib/toast.ts";

/** The worker's remote desktop, on with your passkey and off with nothing asked; no row where it has none. */
export function RemoteRow({ m }: { m: Machine }) {
  const c = useClient();
  const [asking, setAsking] = useState(false);
  const r = m.screen?.remote;
  if (!r) return null;
  const send = (remoteDesktop: boolean) =>
    c.request("machineDecide", { machine: m.id, decision: "update", remoteDesktop });
  const change = (on: boolean) => {
    if (on) setAsking(true);
    else send(false).catch((e: Error) => toast(e.message));
  };
  return (
    <>
      <MCell
        label="Remote Desktop"
        testId="setting-remote"
        right={<Toggle on={r.state !== "off"} label="Remote Desktop" onChange={change} />}
      />
      {asking && (
        <PasskeySheet
          title={`Turn on the remote desktop of ${m.name}?`}
          icon="monitor"
          testId="remote-on"
          send={() => send(true)}
          onClose={() => setAsking(false)}
        >
          <p className="l2">You can then see, hear and control it from your signed-in devices.</p>
        </PasskeySheet>
      )}
    </>
  );
}
