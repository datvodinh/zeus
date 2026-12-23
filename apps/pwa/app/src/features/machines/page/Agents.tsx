import type { MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { useState } from "react";
import { AgentRow } from "../../../components/agents/AgentRow.tsx";
import { SignInSheet, signsIn } from "../../../components/agents/SignInSheet.tsx";
import { planOf, signInOn } from "../../../components/agents/signs.ts";
import { Page } from "../../../components/chrome/Page.tsx";
import { harnessName } from "../../../lib/names.ts";
import { navigate } from "../../../lib/router.ts";
import { machinePath } from "../../../lib/window/desktop.ts";

export function AgentsPage({ m, info }: { m: MachineVm; info: Machine | undefined }) {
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
      </div>
      {signing && <SignInSheet harness={signing} machine={m.name} onClose={() => setSigning("")} />}
    </Page>
  );
}
