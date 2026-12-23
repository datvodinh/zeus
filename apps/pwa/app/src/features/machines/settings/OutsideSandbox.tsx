import type { MachineVm } from "@app/client";
import { Toggle } from "@app/ui";
import { useState } from "react";
import { MCell } from "../../../components/form/MCell.tsx";
import { PasskeySheet } from "../../../components/form/PasskeySheet.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { useWide } from "../../../hooks/useWide.ts";
import { toast } from "../../../lib/toast.ts";

/** Run Outside the Sandbox: on reaches the worker itself, so it confirms with your passkey; off asks nothing. */
export function OutsideSandbox({ m }: { m: MachineVm }) {
  const c = useClient();
  const label = useWide() ? "Run outside the sandbox" : "Run Outside the Sandbox";
  const [asking, setAsking] = useState(false);
  const send = (on: boolean) =>
    c.request("machineDecide", { machine: m.id, decision: "update", harnesses: [], hostScripts: on });
  const change = (on: boolean) => {
    if (on) setAsking(true);
    else send(false).catch((e: Error) => toast(e.message));
  };
  return (
    <>
      <MCell label={label} right={<Toggle on={m.hostScripts} label={label} onChange={change} />} />
      {asking && (
        <PasskeySheet
          title={`Let scripts run outside the sandbox on ${m.name}?`}
          testId="outside"
          send={() => send(true)}
          onClose={() => setAsking(false)}
        />
      )}
    </>
  );
}
