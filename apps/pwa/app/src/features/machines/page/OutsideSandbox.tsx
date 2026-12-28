import type { MachineVm } from "@app/client";
import { Row, Toggle } from "@app/ui";
import { useState } from "react";
import { PasskeySheet } from "../../../components/form/PasskeySheet.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { toast } from "../../../lib/toast.ts";

const label = "Run scripts without a sandbox";

export function OutsideSandbox({ m }: { m: MachineVm }) {
  const c = useClient();
  const [asking, setAsking] = useState(false);
  const send = (on: boolean) =>
    c.request("machineDecide", { machine: m.id, decision: "update", harnesses: [], hostScripts: on });
  const change = (on: boolean) => {
    if (on) setAsking(true);
    else send(false).catch((e: Error) => toast(e.message));
  };
  return (
    <>
      <Row label={label} right={<Toggle on={m.hostScripts} label={label} onChange={change} />} />
      {asking && (
        <PasskeySheet
          title={m.name}
          question="Let scripts run without a sandbox?"
          testId="outside"
          send={() => send(true)}
          onClose={() => setAsking(false)}
        />
      )}
    </>
  );
}
