import { useEffect, useState } from "react";
import { StepSheet } from "../../components/form/StepSheet.tsx";
import { ApproveButtons } from "../../components/machines/ApproveButtons.tsx";
import { ApproveGroups } from "../../components/machines/ApproveGroups.tsx";
import { CopyCommand } from "../../components/machines/CopyCommand.tsx";
import { PairCommand } from "../../components/machines/PairCommand.tsx";
import { PairStatus } from "../../components/machines/PairStatus.tsx";
import { useApprove } from "../../hooks/useApprove.ts";
import { useView } from "../../hooks/useClient.ts";
import { usePairCode } from "../../hooks/usePairCode.ts";

/** Add a Machine: the command, then the computer that asks to join, in one sheet that keeps its size. */
export function AddMachineSheet({ onClose }: { onClose: () => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  // The computers already here when the sheet opened; a new one is the one that asks to join.
  const [known] = useState(() => new Set(fleet.machines.map((m) => m.id)));
  const fresh = fleet.machines.find((m) => !known.has(m.id) || m.status === "pending");
  const waiting = fresh?.status === "pending" ? fresh : undefined;
  const pair = usePairCode();
  const approve = useApprove(waiting, () => onClose());
  useEffect(() => {
    if (fresh?.status === "approved") onClose();
  }, [fresh?.status, onClose]);
  return (
    <StepSheet
      title={waiting && approve.agents ? "Agents" : "Add a Machine"}
      onClose={onClose}
      onBack={waiting && approve.agents ? () => approve.setAgents(false) : undefined}
      testId="add-machine-sheet"
      foot={
        waiting ? (
          <>
            <PairStatus error={approve.err} />
            <ApproveButtons approve={approve} />
          </>
        ) : (
          <>
            <PairStatus waiting error={pair.error} />
            <CopyCommand pair={pair} />
          </>
        )
      }
    >
      <div key={waiting ? "approve" : "command"} className="stepin">
        {waiting ? <ApproveGroups approve={approve} /> : <PairCommand pair={pair} />}
      </div>
    </StepSheet>
  );
}
