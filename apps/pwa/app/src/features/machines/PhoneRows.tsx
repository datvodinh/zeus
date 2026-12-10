import { Icon } from "@app/ui";
import type { ReactNode } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { harnessName } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";

/** The phone's Machines tab opens with Agents and Credentials as rows that push their pages, as the iPhone's
 * (`Features/Machines/MachinesScreen.swift`, `phone`): the agents' harnesses, and the keys with how many ask. */
export function PhoneRows() {
  const agents = useLoad((c) => c.call("agentList", {}, "agents"), []);
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), []);
  const harnesses = [...new Set((agents.data?.agents ?? []).map((a) => harnessName[a.harness] ?? a.harness))];
  const keys = creds.data?.credentials ?? [];
  const asks = keys.filter((k) => k.askEachTime).length;
  const keyLine = keys.length
    ? `${keys.length} ${keys.length === 1 ? "key" : "keys"}${asks ? ` · ${asks} ask every use` : ""}`
    : "";
  return (
    <Grp>
      <MCell
        label={<Two title="Agents" sub={harnesses.join(" · ")} />}
        value={<Icon name="chevR" size="s" />}
        onClick={() => navigate("/machines/agents")}
        testId="open-agents"
      />
      <MCell
        label={<Two title="Credentials" sub={keyLine} />}
        value={<Icon name="chevR" size="s" />}
        onClick={() => navigate("/machines/credentials")}
        testId="open-credentials"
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
