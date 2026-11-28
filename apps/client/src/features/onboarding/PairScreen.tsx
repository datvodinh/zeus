import { Check } from "../../components/form/Check.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { ApproveMachine } from "../../components/machines/ApproveMachine.tsx";
import { PairCommand } from "../../components/machines/PairCommand.tsx";
import { useView } from "../../hooks/useClient.ts";
import { Onb } from "./Onb.tsx";

/** Pair a computer: OS, one command with its code, waiting, then approve it. */
export function PairScreen({ onBack, onContinue }: { onBack: () => void; onContinue: () => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const approved = fleet.machines.filter((m) => m.status === "approved");
  return (
    <Onb
      testId="pair"
      title="Pair a Computer"
      foot={
        <>
          <button type="button" className="mbtn lg" onClick={onBack}>
            Back
          </button>
          <span className="sp" />
          {approved.length === 0 && (
            <button type="button" className="mbtn lg" onClick={onContinue} data-testid="pair-later">
              Pair Later
            </button>
          )}
          <button
            type="button"
            className="mbtn pri lg"
            disabled={approved.length === 0}
            style={approved.length ? undefined : { opacity: 0.4 }}
            onClick={onContinue}
            data-testid="continue"
          >
            Continue
          </button>
        </>
      }
    >
      {approved.length > 0 && (
        <Grp>
          {approved.map((m) => (
            <MCell key={m.id} label={m.name} right={<Check on />} />
          ))}
        </Grp>
      )}
      <PairFlow />
    </Onb>
  );
}

/** Command and code, waiting for the machine, then the approve step (environment and agents). */
export function PairFlow({ onApproved }: { onApproved?: (name: string) => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const pending = fleet.machines.find((m) => m.status === "pending");
  if (pending) return <ApproveMachine machine={pending} onApproved={onApproved} />;
  return <PairCommand />;
}
