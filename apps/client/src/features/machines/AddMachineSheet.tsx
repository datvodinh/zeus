import { useEffect, useState } from "react";
import { StepSheet } from "../../components/form/StepSheet.tsx";
import { ApproveButtons } from "../../components/machines/ApproveButtons.tsx";
import { ApproveGroups } from "../../components/machines/ApproveGroups.tsx";
import { CopyCommand } from "../../components/machines/CopyCommand.tsx";
import { PairCommand } from "../../components/machines/PairCommand.tsx";
import { PairStatus } from "../../components/machines/PairStatus.tsx";
import { useApprove } from "../../hooks/useApprove.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { usePairCode } from "../../hooks/usePairCode.ts";

/** Add a Machine: the command, then the computer that asks to join, in one sheet that keeps its size. */
export function AddMachineSheet({ onClose }: { onClose: () => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  // The computers already here when the sheet opened; a new one is the one that asks to join.
  // Taken once the list has loaded, so a sheet opened by address on a fresh page doesn't take a computer that was
  // already there for the new one and close at once.
  const [known, setKnown] = useState<Set<string> | undefined>(() =>
    fleet.loaded ? new Set(fleet.machines.map((m) => m.id)) : undefined,
  );
  if (!known && fleet.loaded) setKnown(new Set(fleet.machines.map((m) => m.id)));
  const fresh = known && fleet.machines.find((m) => !known.has(m.id) || m.status === "pending");
  const waiting = fresh?.status === "pending" ? fresh : undefined;
  const pair = usePairCode();
  const c = useClient();
  // What the worker is for: kept while it joins, and set on it once it is approved, here or from the Inbox.
  const [about, setAbout] = useState("");
  const finish = (id: string | undefined) => {
    const description = about.trim();
    if (id && description)
      void c.request("machineDecide", { machine: id, decision: "update", description }).catch(() => {});
    onClose();
  };
  const approve = useApprove(waiting, () => finish(waiting?.id));
  const approved = fresh?.status === "approved" ? fresh.id : "";
  useEffect(() => {
    if (approved) finish(approved);
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- once, when the worker is approved
  }, [approved]);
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
      {!(waiting && approve.agents) && (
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
