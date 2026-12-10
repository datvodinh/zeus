import type { MachineVm } from "@app/client";
import { Toggle } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { toast } from "../../lib/toast.ts";
import { type Ask, RealScreenSheet } from "./RealScreenSheet.tsx";

/** The computer's real screen: off until you turn it on with your passkey; computer threads use it only once you
 * also let agents use it. Turning either off needs no passkey. */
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
      <Grp head="Real screen" testId="real-screen">
        <MCell
          label="Show Real Screen"
          testId="host-screen"
          right={
            <Toggle
              on={m.hostOn}
              label="Show Real Screen"
              onChange={(on) => (on ? setAsking("screen") : void off("screen"))}
            />
          }
        />
        <MCell
          label="Let Agents Use It"
          testId="agents-on-host"
          right={
            <Toggle
              on={m.agentsOnHost}
              label="Let Agents Use It"
              disabled={!m.hostOn}
              onChange={(on) => (on ? setAsking("agents") : void off("agents"))}
            />
          }
        />
      </Grp>
      {asking && <RealScreenSheet m={m} ask={asking} onClose={() => setAsking(null)} />}
    </>
  );
}
