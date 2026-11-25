// Schedules: list with on/off, detail (action, grant and policy, runs), a run's log, and New Schedule.
import type { Schedule, ScheduleRun } from "@app/protocol";
import { RunLog, ScheduleRow, Segmented, Sheet } from "@app/ui";
import { useState } from "react";
import { useProjects } from "../ctx.tsx";
import {
  Back,
  Field,
  Gb,
  Grp,
  MCell,
  Mg,
  Popup,
  ProjectTabs,
  SearchField,
  SheetFoot,
  Tbar,
} from "../kit.tsx";
import { dayTime, envWord, navigate, toast, useClient, useLoad, useView, useWide } from "../lib.tsx";
import { PhoneTabs } from "./threads.tsx";

const notifyWord: Record<string, string> = {
  always: "Always",
  on_failure: "On failure",
  never: "Never",
  digest: "Digest",
};

function duration(r: ScheduleRun) {
  const ms = Number(r.endedMs) - Number(r.startedMs);
  if (!r.endedMs || ms <= 0) return "";
  const s = Math.round(ms / 1000);
  return s < 60 ? `${s}s` : `${Math.round(s / 60)} min`;
}

function runResult(r: ScheduleRun) {
  const st =
    {
      succeeded: "Succeeded",
      failed: "Failed",
      running: "Running",
      missed: "Missed",
      skipped: "Skipped",
      canceled: "Canceled",
      timed_out: "Timed out",
    }[r.state] ?? r.state;
  const extra = r.state === "failed" || r.state === "timed_out" ? `exit ${r.exitCode}` : duration(r);
  return [st, extra].filter(Boolean).join(" · ");
}

function lastWord(s: Schedule) {
  if (s.state === "paused") return "Paused";
  if (s.state === "pending_approval") return "Waiting for approval";
  return (
    { succeeded: "Succeeded", failed: "Failed", running: "Running", missed: "Missed" }[s.lastState] ?? ""
  );
}

export function SchedulesScreen({ project, id, run }: { project: string; id?: string; run?: string }) {
  const c = useClient();
  const wide = useWide();
  const { projects } = useProjects();
  // Every schedule change and run state arrives on the project's schedules stream; reload when it moves.
  const stream = `schedules:${project}`;
  const head = useView([stream], (c) => c.core.cursors().find((x) => x.stream === stream)?.sinceSeq ?? "0");
  const list = useLoad((c) => c.call("scheduleList", { project }, "schedules"), [project, head]);
  const [q, setQ] = useState("");
  const [add, setAdd] = useState(false);
  const items = (list.data?.schedules ?? []).filter((s) => s.name.toLowerCase().includes(q.toLowerCase()));
  const sel = id ? items.find((s) => s.id === id) : wide ? items[0] : undefined;
  const act = async (sid: string, action: string) => {
    try {
      await c.request("scheduleAct", { id: sid, action });
      list.reload();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  return (
    <>
      <Tbar
        title={wide ? (projects.find((x) => x.id === project)?.name ?? "") : id ? (sel?.name ?? "") : ""}
        center={wide && <ProjectTabs project={project} on="Schedules" />}
        left={
          !wide &&
          (id ? (
            <Back to={run ? `/p/${project}/schedules/${id}` : `/p/${project}/schedules`} />
          ) : (
            <>
              <Gb icon="x" label="Close" onClick={() => navigate(`/p/${project}`)} />
              <PhoneTabs project={project} on="Schedules" />
            </>
          ))
        }
        right={
          wide ? (
            <>
              <Mg
                items={[
                  {
                    icon: "plus",
                    label: "New Schedule",
                    onClick: () => setAdd(true),
                    testId: "new-schedule",
                  },
                ]}
              />
              <SearchField value={q} onChange={setQ} />
            </>
          ) : (
            !id && <Gb icon="plus" label="New Schedule" onClick={() => setAdd(true)} testId="new-schedule" />
          )
        }
      />
      <div className="mcols">
        {/* Nothing yet: one empty pane, no split. */}
        {items.length > 0 && (
          <div
            className={`mlist ${!wide && id ? "hide-mob" : ""} ${wide ? "" : "mrows"}`}
            style={{ width: wide ? 320 : undefined }}
            data-testid="schedule-list"
          >
            {items.map((s) => (
              <ScheduleRow
                key={s.id}
                name={s.name}
                nextRun={s.state === "active" && s.nextRunMs ? dayTime(Number(s.nextRunMs)) : s.label}
                lastResult={lastWord(s)}
                on={s.state === "active"}
                selected={sel?.id === s.id}
                onToggle={(on) => void act(s.id, on ? "resume" : "pause")}
                onClick={() => navigate(`/p/${project}/schedules/${s.id}`)}
              />
            ))}
          </div>
        )}
        {sel && (wide || id) && (
          <div className="mdet" style={{ overflowY: "auto" }}>
            {run ? (
              <RunDetail s={sel} runId={run} project={project} onRunAgain={() => act(sel.id, "run_now")} />
            ) : (
              <Detail s={sel} project={project} act={act} />
            )}
          </div>
        )}
      </div>
      {add && (
        <NewScheduleSheet
          project={project}
          onClose={() => setAdd(false)}
          onSaved={(s) => {
            setAdd(false);
            list.reload();
            navigate(`/p/${project}/schedules/${s.id}`);
          }}
        />
      )}
    </>
  );
}

function Detail({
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
  const list = [...(runs.data?.runs ?? [])].sort((a, b) => Number(b.forMs) - Number(a.forMs)).slice(0, 20);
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
              label={<span style={{ color: "#fff" }}>{dayTime(Number(r.forMs || r.startedMs))}</span>}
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

function RunDetail({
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

const days = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

function NewScheduleSheet({
  project,
  onClose,
  onSaved,
}: {
  project: string;
  onClose: () => void;
  onSaved: (s: Schedule) => void;
}) {
  const c = useClient();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const [name, setName] = useState("");
  const [kind, setKind] = useState(0);
  const [what, setWhat] = useState("");
  const [when, setWhen] = useState("daily");
  const [time, setTime] = useState("08:00");
  const [day, setDay] = useState("1");
  const [every, setEvery] = useState("15m");
  const [cron, setCron] = useState("0 8 * * *");
  const [env, setEnv] = useState("dev");
  const [machine, setMachine] = useState("");
  const [timeout, setTimeout_] = useState("600");
  const [notify, setNotify] = useState("on_failure");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [h, m] = time.split(":").map((x) => Number(x));
  const cronOf = () => {
    if (when === "daily") return `${m ?? 0} ${h ?? 8} * * *`;
    if (when === "weekdays") return `${m ?? 0} ${h ?? 8} * * 1-5`;
    if (when === "weekly") return `${m ?? 0} ${h ?? 8} * * ${day}`;
    if (when === "cron") return cron.trim();
    return "";
  };
  const save = async () => {
    setBusy(true);
    setErr("");
    try {
      const sc = await c.call(
        "scheduleSet",
        {
          schedule: {
            name: name.trim(),
            project,
            kind: kind === 0 ? "script" : "agent",
            run: kind === 0 ? what.trim() : "",
            goal: kind === 1 ? what.trim() : "",
            cron: when === "every" ? "" : cronOf(),
            every: when === "every" ? every : "",
            tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
            env,
            machine,
            timeoutS: Number(timeout),
            notify,
          },
        },
        "schedule",
      );
      toast(sc.state === "pending_approval" ? "Waiting for approval in the Inbox" : "Schedule saved");
      onSaved(sc);
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const machines = fleet.machines.filter((x) => x.status === "approved");
  return (
    <Sheet title="New Schedule" onClose={onClose}>
      <div className="col" style={{ gap: 14 }} data-testid="new-schedule-sheet">
        <Field label="Name">
          <input
            className="field-in"
            aria-label="Name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            data-testid="schedule-name"
            // biome-ignore lint/a11y/noAutofocus: first field
            autoFocus
          />
        </Field>
        <Field label="Runs">
          <div style={{ width: 300 }}>
            <Segmented options={["Script", "Agent"]} selected={kind} onSelect={setKind} label="Runs" />
          </div>
        </Field>
        <Field label={kind === 0 ? "Script" : "Goal"}>
          <input
            className={`field-in ${kind === 0 ? "mono" : ""}`}
            aria-label={kind === 0 ? "Script" : "Goal"}
            value={what}
            onChange={(e) => setWhat(e.target.value)}
            data-testid="schedule-what"
          />
        </Field>
        <Grp>
          <MCell
            label="When"
            right={
              <Popup
                label="When"
                value={when}
                onChange={setWhen}
                options={[
                  { value: "daily", label: "Every day" },
                  { value: "weekdays", label: "Weekdays" },
                  { value: "weekly", label: "Every week" },
                  { value: "every", label: "Repeating" },
                  { value: "cron", label: "Cron" },
                ]}
                testId="schedule-when"
              />
            }
          />
          {when === "weekly" && (
            <MCell
              label="Day"
              right={
                <Popup
                  label="Day"
                  value={day}
                  onChange={setDay}
                  options={days.map((d, i) => ({ value: String(i), label: d }))}
                />
              }
            />
          )}
          {(when === "daily" || when === "weekdays" || when === "weekly") && (
            <MCell
              label="Time"
              right={
                <input
                  type="time"
                  className="field-in"
                  style={{ flex: "none", width: 110 }}
                  aria-label="Time"
                  value={time}
                  onChange={(e) => setTime(e.target.value)}
                />
              }
            />
          )}
          {when === "every" && (
            <MCell
              label="Every"
              right={
                <Popup
                  label="Every"
                  value={every}
                  onChange={setEvery}
                  options={["5m", "15m", "30m", "1h", "6h", "12h"].map((v) => ({
                    value: v,
                    label: v.replace("m", " min").replace("h", " h"),
                  }))}
                />
              }
            />
          )}
          {when === "cron" && (
            <MCell
              label="Cron"
              right={
                <input
                  className="field-in mono"
                  aria-label="Cron"
                  value={cron}
                  onChange={(e) => setCron(e.target.value)}
                />
              }
            />
          )}
        </Grp>
        <Grp>
          <MCell
            label="Environment"
            right={
              <Popup
                label="Environment"
                value={env}
                onChange={setEnv}
                options={[
                  { value: "dev", label: "Dev" },
                  { value: "staging", label: "Staging" },
                  { value: "prod", label: "Prod" },
                ]}
                testId="schedule-env"
              />
            }
          />
          <MCell
            label="Runs on"
            right={
              <Popup
                label="Runs on"
                value={machine}
                onChange={setMachine}
                options={[
                  { value: "", label: "Any machine" },
                  ...machines.map((x) => ({ value: x.name, label: x.name })),
                ]}
              />
            }
          />
          <MCell
            label="Timeout"
            right={
              <Popup
                label="Timeout"
                value={timeout}
                onChange={setTimeout_}
                options={["60", "300", "600", "1800", "3600"].map((v) => ({
                  value: v,
                  label: `${Number(v) / 60} min`,
                }))}
              />
            }
          />
          <MCell
            label="Notify"
            right={
              <Popup
                label="Notify"
                value={notify}
                onChange={setNotify}
                options={Object.entries(notifyWord).map(([value, label]) => ({ value, label }))}
              />
            }
          />
        </Grp>
        {err && <p className="err">{err}</p>}
        <SheetFoot
          onBack={onClose}
          primary="Save Schedule"
          disabled={!name.trim() || !what.trim()}
          busy={busy}
          onPrimary={save}
        />
      </div>
    </Sheet>
  );
}
