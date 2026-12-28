import type { MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { Row } from "@app/ui";
import { type MouseEvent, useState } from "react";
import { AgentRow } from "../../../components/agents/AgentRow.tsx";
import { agentsUsed, recordOf, startUsing } from "../../../components/agents/allow.ts";
import { SignInSheet } from "../../../components/agents/signin/SignInSheet.tsx";
import { signsIn } from "../../../components/agents/signin/ways.ts";
import { planOf, signInOn } from "../../../components/agents/signs.ts";
import { openMenu, toggles } from "../../../components/menu/menu.ts";
import { agentRecords } from "../../../hooks/useAgentRecords.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { harnessName } from "../../../lib/names.ts";
import { navigate } from "../../../lib/router.ts";

const nameOf = (h: string) => harnessName[h] ?? h;

export function AgentsHere({ m, info }: { m: MachineVm; info: Machine | undefined }) {
  const c = useClient();
  const records = agentRecords.useNow() ?? [];
  const [signing, setSigning] = useState("");
  const { used, others } = agentsUsed(m, info, records);
  const add = (e: MouseEvent<HTMLElement>) => {
    const from = e.currentTarget;
    if (!toggles(from)) return;
    openMenu({
      from,
      items: others.map((h) => ({
        label: nameOf(h),
        onSelect: () => void startUsing(c, m, h, recordOf(records, h)),
        testId: `allow-${h}`,
      })),
      testId: "add-agent-menu",
    });
  };
  if (used.length + others.length === 0) return null;
  return (
    <div className="rows" data-testid="machine-agents">
      {used.map((h) => {
        const found = info && signInOn(info, h);
        const out = found?.state === "no" && signsIn(h);
        return (
          <AgentRow
            key={h}
            harness={h}
            name={nameOf(h)}
            line={found && planOf(found)}
            signIn={out}
            onClick={() => (out ? setSigning(h) : navigate(`/machines/agents/${h}`))}
            testId={`signin-${h}`}
          />
        );
      })}
      {others.length > 0 && <Row label="Add an Agent" className="lone" onClick={add} testId="add-agent" />}
      {signing && info && (
        <SignInSheet
          harness={signing}
          machine={{ id: m.id, name: m.name, sign: signInOn(info, signing) }}
          onClose={() => setSigning("")}
        />
      )}
    </div>
  );
}
