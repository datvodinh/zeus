import { Row } from "@app/ui";
import type { ReactNode } from "react";
import type { Approve } from "../../hooks/machines/useApprove.ts";
import { ApproveAgents } from "./ApproveAgents.tsx";

export function countWord(on: number, of: number): string {
  if (on === 0) return "None";
  return on === of ? "All" : `${on} of ${of}`;
}

export function ApproveGroups({ approve, children }: { approve: Approve; children?: ReactNode }) {
  const m = approve.machine;
  if (!m) return null;
  if (approve.agents) return <ApproveAgents approve={approve} />;
  return (
    <div className="joins" data-testid="approve-machine">
      <p className="q">{m.fingerprint ? "Does it show this code?" : `Add ${m.name}?`}</p>
      {m.fingerprint && (
        <div className="code-big" data-testid="machine-fingerprint">
          {m.fingerprint}
        </div>
      )}
      <div className="rows">
        <Row
          label="Agents"
          value={<span className="num">{countWord(approve.on.length, approve.offered.length)}</span>}
          go
          onClick={() => approve.setAgents(true)}
          testId="approve-agents"
        />
        {children}
      </div>
    </div>
  );
}
