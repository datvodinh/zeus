import { Row, Rows } from "@app/ui";
import { allowOn } from "../../components/agents/allow.ts";
import { useClient } from "../../hooks/useClient.ts";
import type { AgentVm } from "./agents.ts";

export function AllowOn({ a }: { a: AgentVm }) {
  const c = useClient();
  if (a.off.length === 0) return null;
  return (
    <Rows head="Allow it on">
      {a.off.map((m) => (
        <Row
          key={m.id}
          label={m.name}
          right={<span className="btn s">Allow</span>}
          onClick={() => allowOn(c, m, a.harness)}
          testId="allow-on"
        />
      ))}
    </Rows>
  );
}
