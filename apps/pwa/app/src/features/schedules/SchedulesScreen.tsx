import { ScheduleRow } from "@app/ui";
import { type ReactNode, useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Gb } from "../../components/chrome/Gb.tsx";
import { PhoneTabs } from "../../components/chrome/PhoneTabs.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { scheduleMenu } from "../../components/menu/rows.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { Mochi } from "../../components/mochi/Mochi.tsx";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { usePress } from "../../hooks/usePress.ts";
import { useWide } from "../../hooks/useWide.ts";
import { dayTime } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { NewScheduleSheet } from "./NewScheduleSheet.tsx";
import { RunDetail } from "./RunDetail.tsx";
import { Detail } from "./ScheduleDetail.tsx";
import { lastWord } from "./words.ts";

// Schedules: list with on/off, detail (action, grant and policy, runs), a run's log, and New Schedule.
export function SchedulesScreen({
  project,
  id,
  run,
  adding = 0,
}: {
  project: string;
  id?: string;
  run?: string;
  /** Counts presses of a New Schedule button outside the page (the Overview's plus). */
  adding?: number;
}) {
  const c = useClient();
  const wide = useWide();
  // Every schedule change and run state arrives on the project's schedules stream; reload when it moves.
  const stream = `schedules:${project}`;
  const head = useView([stream], (c) => c.core.cursors().find((x) => x.stream === stream)?.sinceSeq ?? "0");
  const list = useLoad((c) => c.call("scheduleList", { project }, "schedules"), [project, head]);
  const [q, setQ] = useState("");
  const [add, setAdd] = useState(false);
  usePress(adding, () => setAdd(true));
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
        title={wide ? "Schedules" : id ? (sel?.name ?? "") : ""}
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
              <button
                type="button"
                className="mbtn"
                style={{ marginRight: 8 }}
                onClick={() => setAdd(true)}
                data-testid="new-schedule"
              >
                New Schedule
              </button>
              <SearchField value={q} onChange={setQ} />
            </>
          ) : (
            !id && <Gb icon="plus" label="New Schedule" onClick={() => setAdd(true)} testId="new-schedule" />
          )
        }
      />
      <div className="mcols">
        <div
          className={`mlist ${!wide && id ? "hide-mob" : ""} ${wide ? "" : "mrows"}`}
          style={{ width: wide ? 320 : undefined }}
          data-testid="schedule-list"
        >
          {list.data && list.data.schedules.length === 0 && (
            <div className="empty-scene" data-testid="schedules-empty">
              <Mochi state="idle" size={160} />
              <b>No schedules yet</b>
            </div>
          )}
          {items.map((s) => (
            <Held key={s.id} s={s} after={list.reload}>
              <ScheduleRow
                name={s.name}
                nextRun={s.state === "active" && s.nextRunMs ? dayTime(Number(s.nextRunMs)) : s.label}
                lastResult={lastWord(s)}
                on={s.state === "active"}
                selected={sel?.id === s.id}
                onToggle={(on) => void act(s.id, on ? "resume" : "pause")}
                onClick={() => navigate(`/p/${project}/schedules/${s.id}`)}
              />
            </Held>
          ))}
        </div>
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

/** A schedule's row with its menu, by right-click or hold: Run Now, then Pause or Resume. */
function Held({
  s,
  after,
  children,
}: {
  s: { id: string; name: string; state: string };
  after: () => void;
  children: ReactNode;
}) {
  const c = useClient();
  const hold = useHold(() => scheduleMenu(c, s, after));
  return <div {...hold}>{children}</div>;
}
