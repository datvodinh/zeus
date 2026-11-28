import type { Schedule } from "@app/protocol";
import { RunLog } from "@app/ui";
import { Back } from "../../components/chrome/Back.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { dayTime } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { runResult } from "./words.ts";

export function RunDetail({
  s,
  runId,
  project,
  onRunAgain,
}: {
  s: Schedule;
  runId: string;
  project: string;
  onRunAgain: () => void;
}) {
  const runs = useLoad(
    (c) => c.call("scheduleRuns", { id: s.id }, "scheduleHistory"),
    [s.id, runId, s.lastState],
  );
  const r = runs.data?.runs.find((x) => x.id === runId);
  if (!r) return null;
  return (
    <div className="col pdet" style={{ gap: 16, maxWidth: 720 }}>
      <div className="row" style={{ gap: 14 }}>
        <Back to={`/p/${project}/schedules/${s.id}`} />
        <span className="sp" />
      </div>
      <RunLog
        title={dayTime(Number(r.forMs || r.startedMs))}
        status={runResult(r)}
        lines={(r.log || "").split("\n")}
        onRunAgain={() => {
          onRunAgain();
          navigate(`/p/${project}/schedules/${s.id}`);
        }}
      />
    </div>
  );
}
