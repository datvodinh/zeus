import { Icon } from "@app/ui";
import type { ReactNode } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { harnessName } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";

/** The phone's Machines tab opens with Agents and Connections as rows that push their pages, as the iPhone's
 * (`Features/Machines/MachinesScreen.swift`, `phone`): the agents' harnesses, and how many connections. */
export function PhoneRows() {
  const agents = useLoad((c) => c.call("agentList", {}, "agents"), []);
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), []);
  const harnesses = [...new Set((agents.data?.agents ?? []).map((a) => harnessName[a.harness] ?? a.harness))];
  const n = (creds.data?.credentials ?? []).filter((c) => c.kind === "connection").length;
  const keyLine = n ? `${n} ${n === 1 ? "connection" : "connections"}` : "";
  return (
    <Grp>
      <MCell
        label={<Two title="Agents" sub={harnesses.join(" · ")} />}
        value={<Icon name="chevR" size="s" />}
        onClick={() => navigate("/machines/agents")}
        testId="open-agents"
      />
      <MCell
        label={<Two title="Connections" sub={keyLine} />}
        value={<Icon name="chevR" size="s" />}
        onClick={() => navigate("/machines/connections")}
        testId="open-connections"
      />
    </Grp>
  );
}

function Two({ title, sub }: { title: string; sub: ReactNode }) {
  return (
    <span className="col">
      <span>{title}</span>
      {sub && <small className="l2">{sub}</small>}
    </span>
  );
}
