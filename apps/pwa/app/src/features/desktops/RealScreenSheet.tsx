import type { MachineVm } from "@app/client";
import { PasskeySheet } from "../../components/form/PasskeySheet.tsx";
import { useClient } from "../../hooks/useClient.ts";

export type Ask = "screen" | "agents";

/** Turning on the real screen, or agents on it, confirms with your passkey (the Apple apps' RealScreenSheet). */
export function RealScreenSheet({ m, ask, onClose }: { m: MachineVm; ask: Ask; onClose: () => void }) {
  const c = useClient();
  return (
    <PasskeySheet
      title={
        ask === "screen"
          ? `Turn on the real screen of ${m.name}?`
          : `Let agents use the real screen of ${m.name}?`
      }
      icon={ask === "screen" ? "monitor" : "cursor"}
      testId="host"
      send={() =>
        c.request("machineDecide", {
          machine: m.id,
          decision: "update",
          harnesses: [],
          ...(ask === "screen" ? { hostScreen: true } : { agentsOnHost: true }),
        })
      }
      onClose={onClose}
    />
  );
}
