import { pairStage } from "../../components/machines/pairStage.ts";
import { useView } from "../useClient.ts";
import type { WaitingMachine } from "./useApprove.ts";
import { usePairCode } from "./usePairCode.ts";

/** A pairing as Add a Machine shows it: the code, where it is, and the computer to approve. */
export function usePairing() {
  const pair = usePairCode();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const { progress, quietFor } = pair;
  const stage = pairStage(progress, quietFor);
  let machine: WaitingMachine | undefined;
  if (stage === "approve" && progress) {
    machine = fleet.machines.find((m) => m.id === progress.machine) ?? {
      id: progress.machine,
      name: progress.machineName,
      os: progress.os,
      arch: progress.arch,
      harnesses: [],
    };
  }
  return { pair, stage, progress, machine };
}
