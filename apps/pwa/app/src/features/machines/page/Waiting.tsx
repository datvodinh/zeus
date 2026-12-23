import { Page } from "../../../components/chrome/Page.tsx";
import { ApproveButtons } from "../../../components/machines/ApproveButtons.tsx";
import { ApproveGroups } from "../../../components/machines/ApproveGroups.tsx";
import { PairStatus } from "../../../components/machines/PairStatus.tsx";
import { useApprove, type WaitingMachine as Waiting } from "../../../hooks/machines/useApprove.ts";
import { useWideWindow } from "../../../hooks/page/useWide.ts";

export function WaitingPage({ machine }: { machine: Waiting }) {
  const approve = useApprove(machine);
  const wide = useWideWindow();
  const inside = approve.agents;
  return (
    <Page
      title={inside ? "Agents" : machine.name}
      sub={inside ? machine.name : "Wants to join"}
      capsule={!inside}
      back={inside ? () => approve.setAgents(false) : wide ? undefined : "/machines"}
      testId="machine-waiting"
      foot={
        <>
          {approve.err && <PairStatus error={approve.err} />}
          <ApproveButtons approve={approve} />
        </>
      }
    >
      <ApproveGroups approve={approve} />
    </Page>
  );
}
