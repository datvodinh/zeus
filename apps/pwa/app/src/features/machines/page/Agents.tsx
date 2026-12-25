import type { MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { useState } from "react";
import { AgentRow } from "../../../components/agents/AgentRow.tsx";
import { allowOn, keptOff } from "../../../components/agents/allow.ts";
import { SignInSheet } from "../../../components/agents/signin/SignInSheet.tsx";
import { signsIn } from "../../../components/agents/signin/ways.ts";
import { planOf, signInOn } from "../../../components/agents/signs.ts";
import { Page } from "../../../components/chrome/Page.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { harnessName } from "../../../lib/names.ts";
import { navigate } from "../../../lib/router.ts";
import { machinePath } from "../../../lib/window/desktop.ts";

export function AgentsPage({ m, info }: { m: MachineVm; info: Machine | undefined }) {
  const c = useClient();
  const [signing, setSigning] = useState("");
  const harnesses = m.harnesses.filter((h) => h !== "script");
  return (
    <Page title="Agents" sub={m.name} back={machinePath(m.id)} testId="machine-signins">
      <div className="rows">
        {harnesses.map((h) => {
          const found = info && signInOn(info, h);
          const out = found?.state === "no" && signsIn(h);
          return (
            <AgentRow
              key={h}
              harness={h}
              name={harnessName[h] ?? h}
              line={found ? planOf(found) : undefined}
              signIn={out}
              onClick={() => (out ? setSigning(h) : navigate(`/machines/agents/${h}`))}
              testId={`signin-${h}`}
            />
          );
        })}
        {keptOff(m, info).map((h) => (
          <AgentRow
            key={h}
            harness={h}
            name={harnessName[h] ?? h}
            line="Not allowed here"
            right={<span className="btn s">Allow</span>}
            onClick={() => allowOn(c, m, h)}
            testId={`allow-${h}`}
          />
        ))}
      </div>
      {signing && info && (
        <SignInSheet
          harness={signing}
          machine={{ id: m.id, name: m.name, sign: signInOn(info, signing) }}
          onClose={() => setSigning("")}
        />
      )}
    </Page>
  );
}
