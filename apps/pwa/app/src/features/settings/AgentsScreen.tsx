import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { Agents } from "./agents/Agents.tsx";

/**
 * Machines > Agents (as the Mac's Machines page has it): the coordinator's hosts and failover, then each agent's
 * setup. With an id, that agent's page.
 */
export function AgentsScreen({ id }: { id?: string }) {
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  return (
    <>
      <Tbar
        title="Agents"
        left={id ? <Back to="/machines/agents" label="Agents" /> : <Back to="/settings" label="Settings" />}
      />
      <div className="col vs page-col" style={{ gap: 22 }} data-testid="settings-agents">
        {settings.data && <Agents s={settings.data} id={id} reload={settings.reload} />}
      </div>
    </>
  );
}
