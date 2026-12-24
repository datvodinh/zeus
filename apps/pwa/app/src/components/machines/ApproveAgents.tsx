import { Toggle } from "@app/ui";
import type { Approve } from "../../hooks/machines/useApprove.ts";
import { harnessName } from "../../lib/names.ts";
import { AgentRow } from "../agents/AgentRow.tsx";

export function ApproveAgents({ approve }: { approve: Approve }) {
  return (
    <div className="rows" data-testid="approve-agents-page">
      {approve.offered.map((h) => (
        <AgentRow
          key={h}
          harness={h}
          name={harnessName[h] ?? h}
          right={
            <Toggle
              on={approve.on.includes(h)}
              label={harnessName[h] ?? h}
              onChange={(x) => approve.toggle(h, x)}
            />
          }
        />
      ))}
    </div>
  );
}
