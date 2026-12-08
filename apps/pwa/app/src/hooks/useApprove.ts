import { useLayoutEffect, useState } from "react";
import { toast } from "../lib/toast.ts";
import { useClient } from "./useClient.ts";

export interface WaitingMachine {
  id: string;
  name: string;
  os: string;
  arch: string;
  harnesses: string[];
  env: string;
}

function offeredBy(m: WaitingMachine): string[] {
  return (m.harnesses.length ? m.harnesses : ["claude-code", "codex", "computer-use"]).filter(
    (h) => h !== "script",
  );
}

/** What you choose for a computer that asks to join: its environment and agents, and whether Agents is open. */
export function useApprove(machine: WaitingMachine | undefined, onApproved?: (name: string) => void) {
  const c = useClient();
  const [env, setEnv] = useState("dev");
  const [on, setOn] = useState<string[]>([]);
  const [agents, setAgents] = useState(false);
  // Off: the computer runs coordinators only, so its environment and agents don't apply.
  const [threads, setThreads] = useState(true);
  const [err, setErr] = useState("");
  const id = machine?.id;
  useLayoutEffect(() => {
    setAgents(false);
    setThreads(true);
    setErr("");
    setEnv(machine?.env || "dev");
    setOn(machine ? offeredBy(machine).filter((h) => h !== "codex") : []);
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- start over only when another computer asks
  }, [id]);
  const offered = machine ? offeredBy(machine) : [];
  const decide = async (decision: "approve" | "revoke") => {
    if (!machine) return;
    setErr("");
    try {
      await c.request("machineDecide", {
        machine: machine.id,
        decision,
        env: decision === "approve" ? env : "",
        harnesses: decision === "approve" ? offered.filter((h) => on.includes(h)) : [],
        role: decision === "approve" && !threads ? "coordinator" : "",
      });
      if (decision === "approve") {
        toast(`${machine.name} is ready`);
        onApproved?.(machine.name);
      }
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  return {
    machine,
    env,
    setEnv,
    offered,
    on,
    toggle: (h: string, x: boolean) => setOn((was) => (x ? [...was, h] : was.filter((y) => y !== h))),
    agents,
    setAgents,
    threads,
    setThreads,
    err,
    decide,
  };
}

export type Approve = ReturnType<typeof useApprove>;
