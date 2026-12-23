import { stepped } from "@app/client";
import { useLayoutEffect, useState } from "react";
import { useAuth } from "../useAuth.ts";
import { useClient } from "../useClient.ts";

export interface WaitingMachine {
  id: string;
  name: string;
  os: string;
  arch: string;
  harnesses: string[];
  /** From its key, as it printed it while it paired; absent where only the pairing's progress names it. */
  fingerprint?: string;
}

function offeredBy(m: WaitingMachine): string[] {
  return (m.harnesses.length ? m.harnesses : ["claude-code", "codex", "computer-use"]).filter(
    (h) => h !== "script",
  );
}

const allowed = (offered: string[], on: string[]): string[] => {
  if (on.length === offered.length) return [];
  return on.length > 0 ? on : ["script"];
};

/** What you choose for a computer that asks to join: its agents, and whether Agents is open. */
export function useApprove(machine: WaitingMachine | undefined, onApproved?: (name: string) => void) {
  const c = useClient();
  // An owner with no passkey passes step-up, so only an owner with one is asked for it.
  const passkey = (useAuth().auth.passkeys ?? 0) > 0;
  const [off, setOff] = useState<string[]>([]);
  const [agents, setAgents] = useState(false);
  // Off: the computer runs coordinators only, so its agents don't apply.
  const [threads, setThreads] = useState(true);
  const [err, setErr] = useState("");
  const id = machine?.id;
  useLayoutEffect(() => {
    setAgents(false);
    setThreads(true);
    setErr("");
    setOff([]);
  }, [id]);
  const offered = machine ? offeredBy(machine) : [];
  const on = offered.filter((h) => !off.includes(h));
  const decide = async (decision: "approve" | "revoke") => {
    if (!machine) return;
    setErr("");
    try {
      const send = () =>
        c.request("machineDecide", {
          machine: machine.id,
          decision,
          harnesses: decision === "approve" ? allowed(offered, on) : [],
          role: decision === "approve" && !threads ? "coordinator" : "",
        });
      // Approving trusts the computer with runs and secrets, so the broker asks for the passkey; removing never does.
      await (decision === "approve" ? stepped(send) : send());
      if (decision === "approve") onApproved?.(machine.name);
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  return {
    machine,
    offered,
    on,
    toggle: (h: string, x: boolean) => setOff((was) => (x ? was.filter((y) => y !== h) : [...was, h])),
    agents,
    setAgents,
    threads,
    setThreads,
    err,
    decide,
    passkey,
  };
}

export type Approve = ReturnType<typeof useApprove>;
