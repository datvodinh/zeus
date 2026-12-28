import type { ModelPick } from "../../components/form/ModelChoice.tsx";
import { useSettings } from "../../hooks/useSettings.ts";
import { hostHarnesses } from "../../lib/names.ts";

export function useCoordinatorModel(): ModelPick | undefined {
  const { s, put } = useSettings();
  const hosts = s?.coordinatorHosts ?? [];
  const [first] = hosts;
  if (!first) return undefined;
  const onPick = (harness: string, model: string) => {
    const host = { $typeName: "protocol.v1.CoordinatorHost" as const, harness, model, noLogin: false };
    const others = s?.coordinatorAlone ? [] : hosts.filter((h) => h.harness !== harness);
    return put({ coordinatorHosts: [host, ...others] });
  };
  return { harness: first.harness, model: first.model, agents: hostHarnesses, onPick };
}
