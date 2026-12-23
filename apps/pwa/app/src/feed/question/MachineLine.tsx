import type { QuestionMachineVm } from "@app/client";
import { useView } from "../../hooks/useClient.ts";
import { systemName } from "./answers.ts";

export function MachineLine({ m }: { m: QuestionMachineVm }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const online = fleet.machines.find((x) => x.id === m.id)?.online ?? false;
  return (
    <p className="t-sub t2" data-testid="question-machine">
      <b className="t1">{m.name}</b>,{" "}
      {[systemName(m.os), online ? "online" : "offline"].filter(Boolean).join(", ")}
    </p>
  );
}
