import type { Schedule } from "@app/protocol";
import { Button, Row } from "@app/ui";
import { useEffect, useRef, useState } from "react";
import { MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { SavedRow, SavedWords } from "../../components/form/SavedField.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { dayTime } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { History } from "./History.tsx";
import { RhythmRows } from "./RhythmRows.tsx";
import { type Rhythm, rhythmOf, timesOf } from "./rhythm.ts";
import { useMachineChoices } from "./useMachineChoices.ts";
import { isBad, limitsWith, nextWords, ranAt, result, tellWord } from "./words.ts";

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
  const script = s.kind === "script";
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
      <SavedWords
        label={script ? "The command" : "What to do"}
        value={script ? s.run : s.goal}
        needed
        mono={script}
        onSave={(text) => void save(script ? { run: text } : { goal: text })}
        testId="schedule-words"
      />
      <Given s={s} save={save} />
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
        label="Notify me"
        right={
          <Popup
            label="Notify me"
            value={s.notify in tellWord ? s.notify : "never"}
            options={Object.entries(tellWord).map(([value, label]) => ({ value, label }))}
            onChange={(notify) => void save({ notify })}
          />
        }
      />
    </div>
  );
}

function Given({ s, save }: { s: Schedule; save: (patch: Partial<Schedule>) => Promise<void> }) {
  const machines = useMachineChoices(s.machine);
  const limit = s.timeoutS || 600;
  const given: [string, string][] = [
    ["Keys", s.secrets.join(", ")],
    ["Network", s.egress.join(", ")],
    ["Commands", s.commands.join(", ")],
  ];
  return (
    <div className="rows" data-testid="schedule-grants">
      <SavedRow
        label="Name"
        value={s.name}
        needed
        onSave={(name) => void save({ name })}
        testId="schedule-name"
      />
      <Row
        label="Machine"
        right={
          <Popup
            label="Machine"
            value={s.machine}
            options={machines}
            onChange={(machine) => void save({ machine })}
            testId="schedule-machine"
          />
        }
      />
      <Row
        label="Time limit"
        right={
          <Popup
            label="Time limit"
            value={String(limit)}
            options={limitsWith(limit)}
            onChange={(seconds) => void save({ timeoutS: Number(seconds) })}
            testId="schedule-limit"
          />
        }
      />
      {given
        .filter(([, value]) => value)
        .map(([label, value]) => (
          <Row key={label} label={label} value={value} />
        ))}
    </div>
  );
}
