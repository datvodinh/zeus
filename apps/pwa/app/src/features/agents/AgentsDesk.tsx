import { AgentScreen } from "./AgentScreen.tsx";
import { useAgents } from "./useAgents.ts";

/** The agent that is open of the list beside the strip, the first one until you pick. */
export function AgentsDesk({ id }: { id?: string }) {
  const { list, loaded } = useAgents();
  const open = id ?? (loaded ? list[0]?.harness : undefined);
  return open ? <AgentScreen key={open} id={open} /> : null;
}
