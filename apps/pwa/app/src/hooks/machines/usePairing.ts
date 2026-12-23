import { type PairStage, pairStage } from "../../components/machines/pairStage.ts";
import { useView } from "../useClient.ts";
import type { WaitingMachine } from "./useApprove.ts";
import { usePairCode } from "./usePairCode.ts";

/** A pairing as Add a Machine and the Pair step show it: the code, where it is, and the computer to approve. */
export function usePairing() {
  const pair = usePairCode();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const p = pair.progress;
  // A broker before v1.62 says nothing about the code: any computer that waits is the one to approve.
  const legacy = !pair.id;
  const pending = legacy ? fleet.machines.find((m) => m.status === "pending") : undefined;
  const stage: PairStage = legacy ? (pending ? "approve" : "waiting") : pairStage(p, pair.quietFor);
  let machine: WaitingMachine | undefined = pending;
  if (stage === "approve" && p) {
    machine = fleet.machines.find((m) => m.id === p.machine) ?? {
      id: p.machine,
      name: p.machineName,
      os: p.os,
      arch: p.arch,
      harnesses: [],
    };
  }
  // The broker names the key once the computer is in the fleet; the progress card shows it from then on.
  const fingerprint = (p && fleet.machines.find((m) => m.id === p.machine)?.fingerprint) || "";
  return { pair, stage, progress: p, machine, fleet, fingerprint };
}

export type Pairing = ReturnType<typeof usePairing>;
