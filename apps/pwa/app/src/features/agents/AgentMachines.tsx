import { Row, Rows, Toggle } from "@app/ui";
import { useState } from "react";
import { startUsing, uses } from "../../components/agents/allow.ts";
import { SignInSheet } from "../../components/agents/signin/SignInSheet.tsx";
import { signsIn } from "../../components/agents/signin/ways.ts";
import { planOf } from "../../components/agents/signs.ts";
import { useClient } from "../../hooks/useClient.ts";
import type { AgentVm } from "./agents.ts";
import type { Agents } from "./useAgents.ts";

export function AgentMachines({ a, all }: { a: AgentVm; all: Agents }) {
  const c = useClient();
  const [signing, setSigning] = useState("");
  const machine = a.on.find((m) => m.id === signing);
  const names = a.on.map((m) => m.name);
  const on = names.filter((name) => uses(a.record, name));
  const set = (name: string, now: boolean) => {
    const next = names.filter((n) => (n === name ? now : on.includes(n)));
    if (next.length > 0) all.save(a, { machines: next.length === names.length ? [] : next });
  };
  return (
    <Rows head="Machines" testId="agent-machines">
      {a.on.map((m) =>
        m.sign?.state === "no" && signsIn(a.harness) ? (
          <Row
            key={m.id}
            label={m.name}
            sub="Not signed in"
            right={<span className="btn s">Sign In</span>}
            onClick={() => setSigning(m.id)}
            testId="agent-sign-in"
          />
        ) : (
          <Row
            key={m.id}
            label={m.name}
            sub={planOf(m.sign)}
            right={
              <Toggle
                on={on.includes(m.name)}
                label={m.name}
                disabled={on.length === 1 && on[0] === m.name}
                onChange={(now) => set(m.name, now)}
              />
            }
            testId="agent-machine"
          />
        ),
      )}
      {a.off.map((m) => (
        <Row
          key={m.id}
          label={m.name}
          right={
            <Toggle
              on={false}
              label={m.name}
              onChange={() => void startUsing(c, m, a.harness, a.record.id ? a.record : undefined)}
            />
          }
          testId="allow-on"
        />
      ))}
      {machine && <SignInSheet harness={a.harness} machine={machine} onClose={() => setSigning("")} />}
    </Rows>
  );
}
