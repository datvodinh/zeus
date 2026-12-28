import { useView } from "../../hooks/useClient.ts";

export function useMachineChoices(now = "") {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const names = fleet.machines.filter((m) => m.status === "approved").map((m) => m.name);
  return [
    { value: "", label: "Any machine" },
    ...[...new Set([...names, ...(now ? [now] : [])])].map((name) => ({ value: name, label: name })),
  ];
}
