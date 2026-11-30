import { Check } from "../../components/form/Check.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { ApproveButtons } from "../../components/machines/ApproveButtons.tsx";
import { ApproveGroups } from "../../components/machines/ApproveGroups.tsx";
import { CopyCommand } from "../../components/machines/CopyCommand.tsx";
import { PairCommand } from "../../components/machines/PairCommand.tsx";
import { PairStatus } from "../../components/machines/PairStatus.tsx";
import { useApprove } from "../../hooks/useApprove.ts";
import { useView } from "../../hooks/useClient.ts";
import { usePairCode } from "../../hooks/usePairCode.ts";
import { Onb } from "./Onb.tsx";

/** Pair a computer: the command, then the computer that asks to join, with one row of buttons at every step. */
export function PairScreen({ onBack, onContinue }: { onBack: () => void; onContinue: () => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const approved = fleet.machines.filter((m) => m.status === "approved");
  const waiting = fleet.machines.find((m) => m.status === "pending");
  const done = !waiting && approved.length > 0;
  const pair = usePairCode();
  const approve = useApprove(waiting);
  const agents = !!waiting && approve.agents;
  return (
    <Onb
      testId="pair"
      title={agents ? "Agents" : "Pair a Computer"}
      onBack={agents ? () => approve.setAgents(false) : onBack}
      onSkip={agents || done ? undefined : onContinue}
      foot={
        <div className="col" style={{ gap: 12, flex: 1 }}>
          {waiting ? (
            <>
              {approve.err && <PairStatus error={approve.err} />}
              <ApproveButtons approve={approve} />
            </>
          ) : done ? (
            <button
              type="button"
              className="mbtn pri lg"
              style={{ width: "100%" }}
              onClick={onContinue}
              data-testid="continue"
            >
              Continue
            </button>
          ) : (
            <>
              <PairStatus waiting error={pair.error} />
              <CopyCommand pair={pair} />
            </>
          )}
        </div>
      }
    >
      {approved.length > 0 && !agents && (
        <Grp>
          {approved.map((m) => (
            <MCell key={m.id} label={m.name} right={<Check on />} />
          ))}
        </Grp>
      )}
      {!done && (
        <div key={waiting ? "approve" : "command"} className="stepin">
          {waiting ? <ApproveGroups approve={approve} /> : <PairCommand pair={pair} />}
        </div>
      )}
    </Onb>
  );
}
