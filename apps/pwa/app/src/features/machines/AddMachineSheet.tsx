import { useEffect, useState } from "react";
import { StepSheet } from "../../components/form/StepSheet.tsx";
import { ApproveButtons } from "../../components/machines/ApproveButtons.tsx";
import { ApproveGroups } from "../../components/machines/ApproveGroups.tsx";
import { CopyCommand } from "../../components/machines/CopyCommand.tsx";
import { PairFailed, PairProgress, PairWaiting } from "../../components/machines/PairCard.tsx";
import { PairStatus } from "../../components/machines/PairStatus.tsx";
import { failureCopy } from "../../components/machines/pairStage.ts";
import { useApprove } from "../../hooks/useApprove.ts";
import { useClient } from "../../hooks/useClient.ts";
import { usePairing } from "../../hooks/usePairing.ts";

/** Add a Machine: the command, then each step of the computer's pairing as the broker reports it, in one sheet. */
export function AddMachineSheet({ onClose }: { onClose: () => void }) {
  const { pair, stage, progress, machine, fingerprint } = usePairing();
  const c = useClient();
  // What the worker is for: kept while it joins, and set on it once it is approved, here or from the Inbox.
  const [about, setAbout] = useState("");
  const describe = (id: string | undefined) => {
    const description = about.trim();
    if (id && description)
      void c.request("machineDecide", { machine: id, decision: "update", description }).catch(() => {});
  };
  const legacy = !pair.id;
  const approve = useApprove(machine, () => {
    if (legacy) {
      describe(machine?.id);
      onClose();
    }
  });
  const approved = stage === "approved" || stage === "online" ? (progress?.machine ?? "") : "";
  useEffect(() => {
    if (approved) describe(approved);
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- once, when the worker is approved
  }, [approved]);
  const asking = stage === "approve" && !!machine;
  const done = (
    <button
      type="button"
      className="mbtn pri lg"
      style={{ width: "100%" }}
      onClick={onClose}
      data-testid="pair-done"
    >
      Done
    </button>
  );
  const failed =
    stage === "failed" && progress ? failureCopy(progress.failure, progress.machineName) : undefined;
  return (
    <StepSheet
      title={asking && approve.agents ? "Agents" : "Add a Machine"}
      onClose={onClose}
      onBack={asking && approve.agents ? () => approve.setAgents(false) : undefined}
      testId="add-machine-sheet"
      foot={
        asking ? (
          <>
            <PairStatus error={approve.err} />
            <ApproveButtons approve={approve} />
          </>
        ) : failed ? (
          <div className="pinrow">
            {failed.done && (
              <button type="button" className="mbtn lg" onClick={onClose} data-testid="pair-done">
                Done
              </button>
            )}
            <button
              type="button"
              className="mbtn pri lg"
              style={{ flex: 1 }}
              onClick={pair.renew}
              data-testid="new-command"
            >
              New Command
            </button>
          </div>
        ) : stage === "online" ? (
          done
        ) : stage === "approved" || stage === "joining" ? (
          <>
            <PairStatus />
            {done}
          </>
        ) : (
          <>
            <PairStatus
              waiting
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
          <ApproveGroups approve={approve} />
        ) : failed && progress ? (
          <PairFailed p={progress} />
        ) : progress && (stage === "joining" || stage === "approved" || stage === "online") ? (
          <PairProgress p={progress} stage={stage} fingerprint={fingerprint} />
        ) : (
          <PairWaiting pair={pair} stage={stage} />
        )}
      </div>
      {(stage === "waiting" || stage === "nocontact" || (asking && !approve.agents)) && (
        <input
          className="field-in"
          style={{ flex: "none", marginTop: 12 }}
          aria-label="Description"
          placeholder="What this worker is for (optional)"
          maxLength={500}
          value={about}
          onChange={(e) => setAbout(e.target.value)}
          data-testid="add-machine-description"
        />
      )}
    </StepSheet>
  );
}
