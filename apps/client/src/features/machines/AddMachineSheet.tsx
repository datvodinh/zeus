import { Sheet } from "@app/ui";
import { useEffect, useMemo } from "react";
import { ApproveMachine } from "../../components/machines/ApproveMachine.tsx";
import { PairCommand } from "../../components/machines/PairCommand.tsx";
import { useView } from "../../hooks/useClient.ts";

/** Add a Machine: command and code, installing, approve (environment and agents), done. */
export function AddMachineSheet({ onClose }: { onClose: () => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const known = useMemo(() => new Set(fleet.machines.map((m) => m.id)), []);
  const fresh = fleet.machines.find((m) => !known.has(m.id) || m.status === "pending");
  const step = fresh?.status === "pending" ? 2 : fresh?.status === "approved" ? 3 : 0;
  useEffect(() => {
    if (step === 3) onClose();
  }, [step, onClose]);
  return (
    <Sheet title="Add a Machine" onClose={onClose} steps={{ count: 4, current: step }}>
      {step === 0 && (
        <>
          <PairCommand />
          <div className="row">
            <span className="sp" />
            <button type="button" className="mbtn lg" onClick={onClose}>
              Cancel
            </button>
          </div>
        </>
      )}
      {step === 2 && fresh && <ApproveMachine machine={fresh} onApproved={() => onClose()} />}
    </Sheet>
  );
}
