import type { MachineVm } from "@app/client";
import { Row, Rows, useDesk } from "@app/ui";
import { Page } from "../../../components/chrome/Page.tsx";
import { useLoad } from "../../../hooks/useClient.ts";
import { useNow } from "../../../hooks/useNow.ts";
import { count, mark } from "../../../lib/format.ts";
import { navigate } from "../../../lib/router.ts";
import { lineOf } from "../words.ts";
import { Remove } from "./Remove.tsx";

function outcome(status: string, rows: number): string {
  if (status === "ok") return count(rows, "row");
  if (status === "denied") return "Not allowed";
  return status === "running" ? "Working" : "Failed";
}

export function NodePage({ m }: { m: MachineVm }) {
  const wide = useDesk();
  const now = useNow(15000);
  const calls =
    useLoad((c) => c.call("nodeCalls", { machine: m.id }, "nodeCalls"), [m.id, now]).data?.calls ?? [];
  return (
    <Page
      title={m.name}
      sub={lineOf(m, [])}
      capsule
      back={wide ? undefined : "/machines"}
      testId="node-detail"
    >
      <Rows head="Commands">
        {m.commands.map((cmd) => (
          <Row
            key={cmd.name}
            label={cmd.signature}
            mono
            value={cmd.write ? "Can change things" : "Only reads"}
            testId="node-command"
          />
        ))}
      </Rows>
      {calls.length > 0 && (
        <Rows head="Last used by">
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
      <Remove m={m} />
    </Page>
  );
}
