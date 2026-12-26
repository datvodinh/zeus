import type { Machine } from "@app/protocol";
import { Row, Toggle } from "@app/ui";
import { useState } from "react";
import { PasskeySheet } from "../../../components/form/PasskeySheet.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { toast } from "../../../lib/toast.ts";

export function RemoteRow({ m, reload }: { m: Machine; reload: () => void }) {
  const c = useClient();
  const [asking, setAsking] = useState(false);
  const r = m.screen?.remote;
  if (!r) return null;
  const send = async (remoteDesktop: boolean) => {
    await c.request("machineDecide", { machine: m.id, decision: "update", remoteDesktop });
    reload();
  };
  const change = (on: boolean) => {
    if (on) setAsking(true);
    else send(false).catch((e: Error) => toast(e.message));
  };
  return (
    <>
      <Row
        label="Remote desktop"
        testId="setting-remote"
        right={<Toggle on={r.state !== "off"} label="Remote desktop" onChange={change} />}
      />
      {asking && (
        <PasskeySheet
          title={m.name}
          question="See, hear and control it from your devices?"
          testId="remote-on"
          send={() => send(true)}
          onClose={() => setAsking(false)}
        />
      )}
    </>
  );
}
