import type { QuestionMachineVm } from "@app/client";
import { Icon } from "@app/ui";
import { useView } from "../../hooks/useClient.ts";
import { systemName } from "./answers.ts";

/** The machine a project asks to use: its glyph, its name, and its system with whether it is online now. */
export function MachineHead({ m }: { m: QuestionMachineVm }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const online = fleet.machines.find((x) => x.id === m.id)?.online ?? false;
  return (
    <div className="qmach" data-testid="question-machine">
      <span className="qglyph">
        <Icon name="monitor" />
      </span>
      <span className="qmtx">
        <b>{m.name}</b>
        <small>
          <i className={online ? "qdot" : "qdot off"} />
          {systemName(m.os)} · {online ? "Online" : "Offline"}
        </small>
      </span>
    </div>
  );
}
