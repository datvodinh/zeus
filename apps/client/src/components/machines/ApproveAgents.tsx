import { Toggle } from "@app/ui";
import type { Approve } from "../../hooks/useApprove.ts";
import { harnessName } from "../../lib/names.ts";
import { Grp } from "../form/Grp.tsx";
import { MCell } from "../form/MCell.tsx";

/** The agents a computer offers, each with its switch. */
export function ApproveAgents({ approve }: { approve: Approve }) {
  return (
    <Grp testId="approve-agents-page">
      {approve.offered.map((h) => (
        <MCell
          key={h}
          label={harnessName[h] ?? h}
          right={
            <Toggle
              on={approve.on.includes(h)}
              label={harnessName[h] ?? h}
              onChange={(x) => approve.toggle(h, x)}
            />
          }
        />
      ))}
    </Grp>
  );
}
