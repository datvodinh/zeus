import type { Schedule } from "@app/protocol";
import { Button, Row } from "@app/ui";
import { useEffect, useRef, useState } from "react";
import { MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { dayTime } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { History } from "./History.tsx";
import { RhythmRows } from "./RhythmRows.tsx";
import { type Rhythm, rhythmOf, timesOf } from "./rhythm.ts";
import { isBad, nextWords, ranAt, result, tellWord } from "./words.ts";

const SHOWN = 20;

export function SchedulePage({
  s,
  home,
  back,
  path,
  act,
  reload,
  onDelete,
}: {
  s: Schedule;
  home: string;
  back?: string;
  path: string;
  act: (id: string, action: string) => Promise<boolean>;
  reload: () => void;
  onDelete: () => void;
}) {
  const c = useClient();
  const { projects } = useProjects();
  const look = useLook(s.project);
  const p = projects.find((x) => x.id === s.project);
  const history = useLoad(
    (x) => x.call("scheduleRuns", { id: s.id }, "scheduleHistory"),
    [s.id, String(s.lastRunMs), s.lastState],
  );
  const runs = (history.data?.runs ?? []).toSorted((a, b) => ranAt(b) - ranAt(a));
  const paused = s.state === "paused";
  const waits = s.state === "pending_approval";
  const save = async (patch: Partial<Schedule>) => {
    try {
      await c.request("scheduleSet", { schedule: { ...s, ...patch } });
    } catch (e) {
      toast((e as Error).message);
    }
    reload();
  };
  const run = async () => {
    if (await act(s.id, paused ? "resume" : "run_now")) history.reload();
  };
  const agenda = home === "/schedules";
  return (
    <Page
      title={s.name}
      sub={agenda ? p?.name : undefined}
      face={look}
      back={back}
      onTitle={agenda ? () => navigate(`/p/${s.project}`) : undefined}
      titleLabel={p && `${s.name}, open ${p.name}`}
      testId="schedule-detail"
      right={
        <MoreMenu
          testId="schedule-more"
          items={[
            ...(waits
              ? []
              : [
                  paused
                    ? { label: "Run Now", onClick: () => void act(s.id, "run_now"), testId: "run-once" }
                    : { label: "Pause", onClick: () => void act(s.id, "pause"), testId: "pause" },
                ]),
            { label: "Delete", danger: true, divider: !waits, onClick: onDelete, testId: "delete" },
          ]}
        />
      }
      foot={
        waits ? (
          <Button wide main onClick={() => navigate("/inbox")}>
            Open Inbox
          </Button>
        ) : (
          <Button wide main onClick={() => void run()} testId={paused ? "resume" : "run-now"}>
            {paused ? "Resume" : "Run Now"}
          </Button>
        )
      }
    >
      <History runs={runs} />
      <Settings s={s} save={save} />
      <div className="card wordsof">
        <p className={s.kind === "script" ? "mono" : "t-body"}>{s.kind === "script" ? s.run : s.goal}</p>
      </div>
      <Grants s={s} />
      {runs.length > 0 && (
        <div className="rows" data-testid="runs">
          {runs.slice(0, SHOWN).map((r) => (
            <Row
              key={r.id}
              label={<span className="num">{dayTime(ranAt(r))}</span>}
              value={<span className={isBad(r) ? "red" : undefined}>{result(r)}</span>}
              onClick={() =>
                navigate(r.thread && s.kind === "agent" ? `/t/${r.thread}` : `${path}/runs/${r.id}`)
              }
              testId="run-row"
            />
          ))}
        </div>
      )}
    </Page>
  );
}

function Settings({ s, save }: { s: Schedule; save: (patch: Partial<Schedule>) => Promise<void> }) {
  const [draft, setDraft] = useState<Rhythm>(() => rhythmOf(s));
  const latest = useRef(draft);
  const { cron, every, atMs } = s;
  useEffect(() => {
    latest.current = rhythmOf({ cron, every, atMs });
    setDraft(latest.current);
  }, [cron, every, atMs]);
  const keep = (r: Rhythm) => {
    const next = timesOf(r);
    if (r.repeat === "once" || (next.cron === s.cron && next.every === s.every)) return;
    if (next.cron || next.every) void save({ ...next, atMs: 0n });
  };
  const change = (r: Rhythm) => {
    latest.current = r;
    setDraft(r);
    if (r.time === draft.time && r.cron === draft.cron && r.repeat !== "cron") keep(r);
  };
  return (
    <div className="rows" onBlur={() => keep(latest.current)}>
      <RhythmRows value={draft} onChange={change} />
      <Row label="Next" value={<span className="num">{nextWords(s)}</span>} />
      <Row
        label="Tell me"
        right={
          <Popup
            label="Tell me"
            value={s.notify in tellWord ? s.notify : "never"}
            options={Object.entries(tellWord).map(([value, label]) => ({ value, label }))}
            onChange={(notify) => void save({ notify })}
          />
        }
      />
    </div>
  );
}

function Grants({ s }: { s: Schedule }) {
  const given: [string, string][] = [
    ["Runs on", s.machine],
    ["Stops after", s.timeoutS && s.timeoutS !== 600 ? `${Math.round(s.timeoutS / 60)} min` : ""],
    ["Connections", s.secrets.join(", ")],
    ["Network", s.egress.join(", ")],
    ["Commands", s.commands.join(", ")],
  ];
  const shown = given.filter(([, v]) => v);
  if (shown.length === 0) return null;
  return (
    <div className="rows" data-testid="schedule-grants">
      {shown.map(([label, value]) => (
        <Row key={label} label={label} value={value} />
      ))}
    </div>
  );
}
