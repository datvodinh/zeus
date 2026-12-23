import type { MachineVm } from "@app/client";
import { Row, Rows, Toggle } from "@app/ui";
import { useState } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { toast } from "../../lib/toast.ts";
import { type Ask, RealScreenSheet } from "./RealScreenSheet.tsx";

export function RealScreenGroup({ m }: { m: MachineVm }) {
  const c = useClient();
  const [asking, setAsking] = useState<Ask | null>(null);
  const off = (what: Ask) =>
    c
      .request("machineDecide", {
        machine: m.id,
        decision: "update",
        harnesses: [],
        ...(what === "screen" ? { hostScreen: false } : { agentsOnHost: false }),
      })
      .catch((e: Error) => toast(e.message));
  return (
    <>
      <Rows testId="real-screen">
        <Row
          label="Control its screen"
          testId="host-screen"
          right={
            <Toggle
              on={m.hostOn}
              label="Control its screen"
              onChange={(on) => (on ? setAsking("screen") : void off("screen"))}
            />
          }
        />
        <Row
          label="Agents use it too"
          testId="agents-on-host"
          right={
            <Toggle
              on={m.agentsOnHost}
              label="Agents use it too"
              disabled={!m.hostOn}
              onChange={(on) => (on ? setAsking("agents") : void off("agents"))}
            />
          }
        />
      </Rows>
      {asking && <RealScreenSheet m={m} ask={asking} onClose={() => setAsking(null)} />}
    </>
  );
}
