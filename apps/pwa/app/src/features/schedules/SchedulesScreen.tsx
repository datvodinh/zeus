import type { Schedule } from "@app/protocol";
import { useState } from "react";
import { Gone } from "../../components/chrome/Gone.tsx";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { usePress } from "../../hooks/page/usePress.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useLook } from "../../hooks/useLook.ts";
import { navigate } from "../../lib/router.ts";
import { HeldSlot } from "./HeldSlot.tsx";
import { NewScheduleSheet } from "./NewScheduleSheet.tsx";
import { RunPage } from "./RunPage.tsx";
import { repeatWords, rhythmOf, takesTime } from "./rhythm.ts";
import { SchedulePage } from "./SchedulePage.tsx";
import { byNext, useSchedules } from "./useSchedules.ts";
import { nextWords } from "./words.ts";

export function SchedulesScreen({
  project,
  id,
  run,
  adding = 0,
  agenda,
}: {
  project: string;
  id?: string;
  run?: string;
  adding?: number;
  agenda?: boolean;
}) {
  const wide = useWideWindow();
  const look = useLook(project);
  const { list, loaded, reload, act, remove } = useSchedules([project], project);
  const [add, setAdd] = useState(false);
  usePress(adding, () => setAdd(true));
  const home = agenda ? "/schedules" : `/p/${project}/schedules`;
  const path = (s: string) => (agenda ? `/schedules/${project}/${s}` : `/p/${project}/schedules/${s}`);
  if (id) {
    const s = list.find((x) => x.id === id);
    if (!s) return loaded ? <Gone what="Schedule" home={home} /> : <Page title="" back={home} />;
    if (run) return <RunPage s={s} runId={run} back={path(id)} act={act} />;
    const back = agenda && wide ? undefined : home;
    return (
      <SchedulePage
        key={id}
        s={s}
        home={home}
        back={back}
        path={path(id)}
        act={act}
        reload={reload}
        onDelete={() => {
          navigate(home, true, true);
          remove(id);
        }}
      />
    );
  }
  return (
    <>
      {loaded && list.length === 0 ? (
        <Nothing look={look} item="mug" words="No schedules yet" testId="schedules-empty" />
      ) : (
        <div data-testid="schedule-list">
          {list.toSorted(byNext).map((s) => (
            <HeldSlot
              key={s.id}
              s={s}
              after={reload}
              className={wide ? "srow2" : "slot rowpress"}
              onClick={() => navigate(path(s.id))}
              testId="schedule-row"
            >
              {wide ? <PaneLine s={s} /> : <PhoneLine s={s} />}
            </HeldSlot>
          ))}
        </div>
      )}
      {add && (
        <NewScheduleSheet
          project={project}
          onClose={() => setAdd(false)}
          onSaved={(s) => {
            setAdd(false);
            reload();
            navigate(path(s.id));
          }}
        />
      )}
    </>
  );
}

function PaneLine({ s }: { s: Schedule }) {
  return (
    <>
      <span className="grow tt">
        <span className="t-strong one">{s.name}</span>
        <span className="ts one">{repeatWords(s)}</span>
      </span>
      <span className={s.state === "paused" ? "t-small num t3" : "t-small num t2"}>{nextWords(s)}</span>
    </>
  );
}

function PhoneLine({ s }: { s: Schedule }) {
  const r = rhythmOf(s);
  const next = s.nextRunMs ? new Date(Number(s.nextRunMs)) : null;
  const time = takesTime(r)
    ? r.time.replace(/^0/, "")
    : (next && `${next.getHours()}:${`${next.getMinutes()}`.padStart(2, "0")}`) || "";
  return (
    <>
      <span className="at num">{time}</span>
      <span className="t-strong one">{s.name}</span>
      <span className="w2 t-sub t2 one">{s.state === "active" ? repeatWords(s) : nextWords(s)}</span>
    </>
  );
}
