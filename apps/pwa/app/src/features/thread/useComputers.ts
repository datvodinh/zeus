import { useView } from "../../hooks/useClient.ts";

export const anyMachine = "Any machine";

export function useComputers(): string[] {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  return fleet.machines.filter((m) => m.status === "approved" && m.role === "computer").map((m) => m.name);
}
