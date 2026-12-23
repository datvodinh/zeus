import type { Client, ThreadVm } from "@app/client";
import type { ModelPick } from "../../components/form/ModelChoice.tsx";
import { pickHarnesses } from "../../lib/names.ts";

export function modelPick(c: Client, t: ThreadVm): ModelPick | undefined {
  if (!pickHarnesses.includes(t.harness) || t.state === "done") return undefined;
  return {
    harness: t.harness,
    model: t.model,
    agents: pickHarnesses,
    onPick: (harness, model) =>
      c.request("threadSetModel", { thread: t.id, model, harness: harness === t.harness ? "" : harness }),
  };
}
