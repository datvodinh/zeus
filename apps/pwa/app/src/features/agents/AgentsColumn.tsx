import { AgentMark } from "../../components/agents/AgentMark.tsx";
import { SideItem } from "../../components/list/SideItem.tsx";
import { SideList } from "../../components/list/SideList.tsx";
import { navigate } from "../../lib/router.ts";
import { arrowKeys } from "../../lib/window/arrowKeys.ts";
import { agentPath, isAgent, usedLine } from "./agents.ts";
import { useAgents } from "./useAgents.ts";

/** Every agent, in the place of the projects. The open one fills the page beside (`AgentsDesk`). */
export function AgentsColumn({ id }: { id?: string }) {
  const { list, loaded } = useAgents();
  const shown = list.find((a) => isAgent(a, id)) ?? (id ? undefined : list[0]);
  return (
    <SideList title="Agents" onKeyDown={arrowKeys} testId="agent-list">
      {loaded &&
        list.map((a) => (
          <SideItem
            key={a.harness}
            lead={<AgentMark harness={a.harness} />}
            title={a.name}
            line={a.line}
            more={usedLine(a)}
            tail={a.out && <span className="btn s">Sign In</span>}
            on={a === shown}
            onClick={() => navigate(agentPath(a))}
            testId="agent-row"
          />
        ))}
    </SideList>
  );
}
