import { Row } from "@app/ui";
import { AgentRow } from "../../components/agents/AgentRow.tsx";
import { useConnections } from "../../hooks/useConnections.ts";
import { navigate } from "../../lib/router.ts";
import { type AgentVm, agentPath } from "./agents.ts";
import { useAgents } from "./useAgents.ts";

const row = (a: AgentVm) => (
  <AgentRow
    key={a.harness}
    harness={a.harness}
    name={a.name}
    line={a.line}
    signIn={a.out}
    onClick={() => navigate(agentPath(a))}
    testId="agent-row"
  />
);

/** The agents on a phone. On the desk they are the list beside the strip (`AgentsColumn`). */
export function AgentsScreen() {
  const { list, loaded } = useAgents();
  if (!loaded) return null;
  return (
    <div className="col over-list" data-testid="agent-list">
      <div className="rows">{list.filter((a) => a.host >= 0).map(row)}</div>
      <div className="rows">{list.filter((a) => a.host < 0).map(row)}</div>
      <Connections />
    </div>
  );
}

function Connections() {
  const { list } = useConnections();
  return (
    <div className="rows">
      <Row
        label="Keys"
        value={<span className="num">{list.length}</span>}
        go
        onClick={() => navigate("/machines/connections")}
        testId="open-connections"
      />
    </div>
  );
}
