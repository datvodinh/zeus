import type { Schedule } from "@app/protocol";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { dayTime } from "../../lib/format.ts";
import { envWord } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";
import { notifyWord, runResult } from "./words.ts";

export function Detail({
  s,
  project,
  act,
}: {
  s: Schedule;
  project: string;
  act: (id: string, a: string) => Promise<void>;
}) {
  const runs = useLoad(
    (c) => c.call("scheduleRuns", { id: s.id }, "scheduleHistory"),
    [s.id, String(s.lastRunMs), s.lastState],
  );
  const [confirm, setConfirm] = useState(false);
  const list = (runs.data?.runs ?? []).toSorted((a, b) => Number(b.forMs) - Number(a.forMs)).slice(0, 20);
  return (
    <div className="col pdet" style={{ gap: 16, maxWidth: 720 }} data-testid="schedule-detail">
      <div className="row" style={{ gap: 14, alignItems: "flex-start" }}>
        <span className="col" style={{ gap: 2 }}>
          <b style={{ fontSize: 20 }}>{s.name}</b>
          <span className="l2" style={{ fontSize: 14 }}>
            {s.label}
          </span>
        </span>
        <span className="sp" />
        {s.state === "active" && (
          <button type="button" className="mbtn lg" onClick={() => act(s.id, "pause")} data-testid="pause">
            Pause
          </button>
        )}
        {s.state === "paused" && (
          <button type="button" className="mbtn lg" onClick={() => act(s.id, "resume")} data-testid="resume">
            Resume
          </button>
        )}
        {s.state !== "pending_approval" && (
          <button
            type="button"
            className="mbtn pri lg"
            onClick={() => act(s.id, "run_now").then(runs.reload)}
            data-testid="run-now"
          >
            Run Now
          </button>
        )}
      </div>
      <div className="grid2">
        <Grp head="Action">
          {s.kind === "script" ? (
            <MCell label="Script" right={<span className="v mono">{s.run}</span>} />
          ) : (
            <MCell label="Goal" value={s.goal} />
          )}
          <MCell label="Timeout" value={`${Math.round(s.timeoutS / 60)} min`} />
          <MCell label="Runs on" value={s.machine || "Any machine"} />
          <MCell label="Environment" value={envWord[s.env] ?? s.env} />
        </Grp>
        <Grp head="Grant and policy">
          <MCell label="Secrets" value={s.secrets.join(", ") || "None"} />
          <MCell label="Network" value={s.egress.join(", ") || "None"} />
          <MCell
            label="Commands"
            value={s.commands.join(", ") || (s.kind === "script" ? s.run.split(/\s/)[0] : "Agent")}
          />
          <MCell label="Notify" value={notifyWord[s.notify] ?? s.notify} />
        </Grp>
      </div>
      {list.length > 0 && (
        <Grp head="Runs" testId="runs">
          {list.map((r) => (
            <MCell
              key={r.id}
              label={<span style={{ color: "var(--l1)" }}>{dayTime(Number(r.forMs || r.startedMs))}</span>}
              value={runResult(r)}
              onClick={() =>
                r.thread && s.kind === "agent"
                  ? navigate(`/t/${r.thread}`)
                  : navigate(`/p/${project}/schedules/${s.id}/runs/${r.id}`)
              }
              testId="run-row"
            />
          ))}
        </Grp>
      )}
      <div className="row" style={{ gap: 8 }}>
        {confirm ? (
          <>
            <button
              type="button"
              className="mbtn dest"
              onClick={() => act(s.id, "delete").then(() => navigate(`/p/${project}/schedules`))}
              data-testid="delete-confirm"
            >
              Delete {s.name}
            </button>
            <button type="button" className="mbtn" onClick={() => setConfirm(false)}>
              Cancel
            </button>
          </>
        ) : (
          <button type="button" className="mbtn dest" onClick={() => setConfirm(true)} data-testid="delete">
            Delete Schedule
          </button>
        )}
      </div>
    </div>
  );
}
