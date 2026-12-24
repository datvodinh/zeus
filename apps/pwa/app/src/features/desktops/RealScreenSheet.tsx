import type { MachineVm } from "@app/client";
import { PasskeySheet } from "../../components/form/PasskeySheet.tsx";
import { useClient } from "../../hooks/useClient.ts";

export type Ask = "screen" | "agents";

const questions: Record<Ask, string> = {
  screen: "Open and control its screen from here?",
  agents: "Let agents use its own screen?",
};

export function RealScreenSheet({ m, ask, onClose }: { m: MachineVm; ask: Ask; onClose: () => void }) {
  const c = useClient();
  return (
    <PasskeySheet
      title={m.name}
      question={questions[ask]}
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
