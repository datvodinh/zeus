import { cx, lookOf } from "@app/ui";
import { Face } from "../../../components/glass/index.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { clock } from "../../../lib/format.ts";
import { HeldSlot } from "../HeldSlot.tsx";
import { repeatWords } from "../rhythm.ts";
import { isBad, isLive, resultLine } from "../words.ts";
import { agendaOf, type Slot } from "./day.ts";
import { openSlot } from "./open.ts";

export function DayList({
  list,
  now,
  after,
}: {
  list: Parameters<typeof agendaOf>[0];
  now: number;
  after: () => void;
}) {
  const { waits, past, next, later } = agendaOf(list, now);
  const row = (x: Slot) => <DaySlot key={x.id} x={x} after={after} />;
  return (
    <div data-testid="agenda">
      <h2 className="day first">Today</h2>
      {past.map(row)}
      <div className="nowline num" data-testid="agenda-now">
        {clock(now)}
      </div>
      {next.map(row)}
      {later.map(({ head, slots }) => (
        <section key={head} data-testid="agenda-day">
          <h2 className="day">{head}</h2>
          {slots.map(row)}
        </section>
      ))}
      {waits.length > 0 && (
        <section data-testid="agenda-waiting">
          <h2 className="day">Not started</h2>
          {waits.map(row)}
        </section>
      )}
    </div>
  );
}

function DaySlot({ x, after }: { x: Slot; after: () => void }) {
  const { projects } = useProjects();
  const { s, run } = x;
  const p = projects.find((y) => y.id === s.project);
  const bad = !!run && isBad(run);
  const live = !!run && isLive(run);
  const waits = s.state === "pending_approval";
  return (
    <HeldSlot s={s} after={after} className="slot rowpress" onClick={() => openSlot(x)} testId="agenda-row">
      <span className="at num">{waits ? "" : clock(x.ms)}</span>
      <span className={cx("t-strong one", run && !bad && !live && "t2")}>{s.name}</span>
      <span className="r">
        <Face look={lookOf(s.project, p?.avatar ?? "")} mood={live ? "work" : undefined} />
      </span>
      <span className={cx("w2 t-sub one", bad ? "red" : "t2")}>
        {run ? resultLine(run) : waits ? "Waits for you in the Inbox" : repeatWords(s)}
      </span>
    </HeldSlot>
  );
}
