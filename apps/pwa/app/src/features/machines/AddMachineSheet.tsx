import { Button, Sheet } from "@app/ui";
import { useEffect, useState } from "react";
import { InputRow } from "../../components/form/InputRow.tsx";
import { ApproveButtons } from "../../components/machines/ApproveButtons.tsx";
import { ApproveGroups } from "../../components/machines/ApproveGroups.tsx";
import { CopyCommand } from "../../components/machines/CopyCommand.tsx";
import { isGoing, PairFailed, PairProgress, PairWaiting } from "../../components/machines/PairCard.tsx";
import { PairStatus } from "../../components/machines/PairStatus.tsx";
import { failureCopy } from "../../components/machines/pairStage.ts";
import { useApprove } from "../../hooks/machines/useApprove.ts";
import { usePairing } from "../../hooks/machines/usePairing.ts";
import { useClient } from "../../hooks/useClient.ts";

export function AddMachineSheet({ onClose }: { onClose: () => void }) {
  const c = useClient();
  const { pair, stage, progress, machine } = usePairing();
  const [about, setAbout] = useState("");
  const describe = (id: string | undefined) => {
    const description = about.trim();
    if (id && description)
      void c.request("machineDecide", { machine: id, decision: "update", description }).catch(() => {});
  };
  const legacy = !pair.id;
  const approve = useApprove(machine, () => {
    if (!legacy) return;
    describe(machine?.id);
    onClose();
  });
  const approved = stage === "approved" || stage === "online" ? (progress?.machine ?? "") : "";
  useEffect(() => {
    if (approved) describe(approved);
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- once, when the machine is approved
  }, [approved]);
  const asking = stage === "approve" && !!machine;
  const agents = asking && approve.agents;
  const failed =
    stage === "failed" && progress ? failureCopy(progress.failure, progress.machineName) : undefined;
  const going = progress && isGoing(stage) ? stage : undefined;
  return (
    <Sheet
      title={agents ? "Agents" : asking ? machine.name : "Add a Machine"}
      onClose={onClose}
      onBack={agents ? () => approve.setAgents(false) : undefined}
      noClose={going === "online"}
      answers={asking}
      width={asking ? 380 : 460}
      testId="add-machine-sheet"
      foot={
        asking ? (
          <>
            {approve.err && <PairStatus error={approve.err} />}
            <ApproveButtons approve={approve} />
          </>
        ) : failed ? (
          <Button main wide onClick={pair.renew} testId="new-command">
            New Command
          </Button>
        ) : going ? (
          <Button main={going === "online"} wide onClick={onClose} testId="pair-done">
            Done
          </Button>
        ) : (
          <>
            <PairStatus
              error={pair.error}
              text={stage === "nocontact" ? "Nothing has reached the broker yet" : undefined}
            />
            <CopyCommand pair={pair} />
          </>
        )
      }
    >
      <div key={stage} className="stepin">
        {asking ? (
          <ApproveGroups approve={approve}>
            <InputRow
              label="For"
              value={about}
              onChange={(v) => setAbout(v.slice(0, 500))}
              placeholder="What it does for you"
              testId="add-machine-description"
            />
          </ApproveGroups>
        ) : failed && progress ? (
          <PairFailed p={progress} />
        ) : going && progress ? (
          <PairProgress p={progress} stage={going} />
        ) : (
          <PairWaiting pair={pair} stage={stage} />
        )}
      </div>
    </Sheet>
  );
}
