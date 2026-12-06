import type { Machine } from "@app/protocol";
import { MCell } from "../../../components/form/MCell.tsx";
import { useLoad } from "../../../hooks/useClient.ts";

const list = (names: string[]) => names.toSorted((a, b) => a.localeCompare(b)).join(", ");

/** "Signed in on linux-02, linux-03": the workers that say this agent is signed in, in words. */
export function signedInWords(harness: string, machines: Machine[]): string {
  const at = (state: string) =>
    machines
      .filter((m) => m.signIns.some((s) => s.harness === harness && s.state === state))
      .map((m) => m.name);
  const yes = at("yes");
  if (yes.length > 0) return `Signed in on ${list(yes)}`;
  // A worker that cannot tell until the agent runs there.
  const unknown = at("unknown");
  if (unknown.length > 0) return `May be signed in on ${list(unknown)}`;
  return "Not signed in on any worker yet: sign in on the worker itself";
}

/**
 * Where an agent is signed in, read only. A sign-in is made on the worker itself and stays there, so there is
 * nothing to pick here. `only` keeps it to the workers the agent may run on; empty means every worker.
 */
export function SignedInOn({ harness, only }: { harness: string; only?: string[] }) {
  const machines = useLoad((c) => c.call("machineList", {}, "machines"), []);
  if (!machines.data) return null;
  const on = machines.data.machines.filter((m) => !only?.length || only.includes(m.name));
  return <MCell label={signedInWords(harness, on)} testId="agent-signed-in" />;
}
