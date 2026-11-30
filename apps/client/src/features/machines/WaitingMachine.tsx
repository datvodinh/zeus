import { Icon } from "@app/ui";
import { ApproveButtons } from "../../components/machines/ApproveButtons.tsx";
import { ApproveGroups } from "../../components/machines/ApproveGroups.tsx";
import { PairStatus } from "../../components/machines/PairStatus.tsx";
import { useApprove, type WaitingMachine as Waiting } from "../../hooks/useApprove.ts";

/** A waiting computer's own page: its groups, with Reject and Approve and Add pinned at the bottom. */
export function WaitingMachine({ machine }: { machine: Waiting }) {
  const approve = useApprove(machine);
  return (
    <div className="col pdet waiting" style={{ gap: 16, maxWidth: 640 }}>
      {approve.agents && (
        <div className="shead">
          <button
            type="button"
            className="roundbtn"
            aria-label="Back"
            onClick={() => approve.setAgents(false)}
            data-testid="agents-back"
          >
            <Icon name="chevL" />
          </button>
          <b>Agents</b>
        </div>
      )}
      <ApproveGroups approve={approve} />
      <div className="pinfoot">
        {approve.err && <PairStatus error={approve.err} />}
        <ApproveButtons approve={approve} />
      </div>
    </div>
  );
}
