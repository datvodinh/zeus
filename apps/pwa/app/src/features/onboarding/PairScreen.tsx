import { Check } from "../../components/form/Check.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { ApproveButtons } from "../../components/machines/ApproveButtons.tsx";
import { ApproveGroups } from "../../components/machines/ApproveGroups.tsx";
import { CopyCommand } from "../../components/machines/CopyCommand.tsx";
import { PairFailed, PairProgress, PairWaiting } from "../../components/machines/PairCard.tsx";
import { PairStatus } from "../../components/machines/PairStatus.tsx";
import { useApprove } from "../../hooks/useApprove.ts";
import { usePairing } from "../../hooks/usePairing.ts";
import { Onb } from "./Onb.tsx";

/** Pair a computer: the command, then each step of its pairing, with one row of buttons at every step. Skip leaves
 * onboarding for the app, where Getting started keeps the steps left. */
export function PairScreen({
  onBack,
  onContinue,
  onSkip,
}: {
  onBack: () => void;
  onContinue: () => void;
  onSkip: () => void;
}) {
  const { pair, stage, progress, machine, fleet, fingerprint } = usePairing();
  const approved = fleet.machines.filter((m) => m.status === "approved");
  const waiting = stage === "approve" ? machine : undefined;
  const busy = stage === "joining" || stage === "failed" || !!waiting;
  const done = !busy && (approved.length > 0 || stage === "approved" || stage === "online");
  const approve = useApprove(waiting);
  const agents = !!waiting && approve.agents;
  const cont = (
    <button
      type="button"
      className="mbtn pri lg"
      style={{ width: "100%" }}
      onClick={onContinue}
      data-testid="continue"
    >
      Continue
    </button>
  );
  return (
    <Onb
      testId="pair"
      title={agents ? "Agents" : "Pair a Computer"}
      onBack={agents ? () => approve.setAgents(false) : onBack}
      onSkip={agents || done ? undefined : onSkip}
      foot={
        <div className="col" style={{ gap: 12, flex: 1 }}>
          {waiting ? (
            <>
              {approve.err && <PairStatus error={approve.err} />}
              <ApproveButtons approve={approve} />
            </>
          ) : done ? (
            cont
          ) : stage === "failed" ? (
            <button
              type="button"
              className="mbtn pri lg"
              style={{ width: "100%" }}
              onClick={pair.renew}
              data-testid="new-command"
            >
              New Command
            </button>
          ) : stage === "joining" ? (
            <PairStatus />
          ) : (
            <>
              <PairStatus
                waiting
                error={pair.error}
                text={stage === "nocontact" ? "Nothing has reached the broker yet" : undefined}
              />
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
      {done && progress && (stage === "approved" || stage === "online") && (
        <PairProgress p={progress} stage={stage} fingerprint={fingerprint} />
      )}
      {!done && (
        <div key={stage} className="stepin">
          {waiting ? (
            <ApproveGroups approve={approve} />
          ) : stage === "failed" && progress ? (
            <PairFailed p={progress} />
          ) : stage === "joining" && progress ? (
            <PairProgress p={progress} stage={stage} fingerprint={fingerprint} />
          ) : (
            <PairWaiting pair={pair} stage={stage} />
          )}
        </div>
      )}
    </Onb>
  );
}
