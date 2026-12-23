import type { MachineVm } from "@app/client";
import { Row, Rows } from "@app/ui";
import { MoreMenu } from "../../../components/chrome/MoreMenu.tsx";
import { Page } from "../../../components/chrome/Page.tsx";
import { useWideWindow } from "../../../hooks/page/useWide.ts";
import { useLoad } from "../../../hooks/useClient.ts";
import { useNow } from "../../../hooks/useNow.ts";
import { mark } from "../../../lib/format.ts";
import { navigate } from "../../../lib/router.ts";
import { count, lineOf } from "../words.ts";
import { useRemoval } from "./useRemoval.tsx";

function outcome(status: string, rows: number): string {
  if (status === "ok") return count(rows, "row");
  if (status === "denied") return "Not allowed";
  return status === "running" ? "Running" : "Failed";
}

export function NodePage({ m }: { m: MachineVm }) {
  const wide = useWideWindow();
  const now = useNow(15000);
  const calls =
    useLoad((c) => c.call("nodeCalls", { machine: m.id }, "nodeCalls"), [m.id, now]).data?.calls ?? [];
  const removal = useRemoval(m);
  return (
    <Page
      title={m.name}
      sub={lineOf(m, [])}
      capsule
      back={wide ? undefined : "/machines"}
      right={<MoreMenu testId="machine-more" items={[{ ...removal.item, divider: false }]} />}
      testId="node-detail"
    >
      <Rows head="Commands">
        {m.commands.map((cmd) => (
          <Row
            key={cmd.name}
            label={cmd.signature}
            mono
            value={cmd.write ? "Writes" : "Reads"}
            testId="node-command"
          />
        ))}
      </Rows>
      {calls.length > 0 && (
        <Rows head="Latest calls">
          {calls.map((r) => (
            <Row
              key={r.id}
              label={r.threadTitle}
              sub={<span className="num">{mark(Number(r.atMs), now)}</span>}
              value={outcome(r.status, r.rows)}
              onClick={r.thread ? () => navigate(`/t/${r.thread}`) : undefined}
              testId="node-call"
            />
          ))}
        </Rows>
      )}
      <div className="rows">
        <Row label="Projects" value="All" />
      </div>
      {removal.ask}
    </Page>
  );
}
