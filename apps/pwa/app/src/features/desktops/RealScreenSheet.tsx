import type { MachineVm } from "@app/client";
import { PasskeySheet } from "../../components/form/PasskeySheet.tsx";
import { useClient } from "../../hooks/useClient.ts";

export function RealScreenSheet({ m, onClose }: { m: MachineVm; onClose: () => void }) {
  const c = useClient();
  return (
    <PasskeySheet
      title={m.name}
      question="Open and control its screen from here?"
      testId="host"
      send={() =>
        c.request("machineDecide", { machine: m.id, decision: "update", harnesses: [], hostScreen: true })
      }
      onClose={onClose}
    />
  );
}
