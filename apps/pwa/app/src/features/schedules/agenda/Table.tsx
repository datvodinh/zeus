import type { Schedule } from "@app/protocol";
import { cx, lookOf } from "@app/ui";
import type { CSSProperties } from "react";
import { Face } from "../../../components/glass/index.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { clock, halves } from "../../../lib/format.ts";
import { HeldSlot } from "../HeldSlot.tsx";
import { repeatWords } from "../rhythm.ts";
import { byNext } from "../useSchedules.ts";
import { isLive, nextWords } from "../words.ts";
import { schedulePath } from "./open.ts";
import { dayStart, marksOf } from "./track.ts";

const HOURS = [0, 6, 12, 18];
const left = (at: number) => ({ left: `${at * 100}%` });
const hour = (part: number, now: number) => ({ ...left(part), "--d": Math.abs(part - now) }) as CSSProperties;

export function Table({
  list,
  now,
  on,
  after,
  onOpen,
}: {
  list: Schedule[];
  now: number;
  on?: string;
  after: () => void;
  onOpen: (path: string) => void;
}) {
  const at = (now - dayStart(now)) / 86_400_000;
  return (
    <div className="table agenda" data-testid="agenda">
      <div className="thead">
        <span className="grow">Name</span>
        <span className="track">
          {HOURS.map((h) => (
            <b key={h} className="num" style={hour(h / 24, at)}>
              {halves() ? h % 12 || 12 : h}
            </b>
          ))}
          <b className="num is" style={{ "--at": `${at * 100}%` } as CSSProperties}>
            {clock(now)}
          </b>
        </span>
        <span className="nx">Next</span>
        <span className="rp">Repeats</span>
      </div>
      <div className="tbody">
        {list.toSorted(byNext).map((s) => (
          <HeldSlot
            key={s.id}
            s={s}
            after={after}
            className={cx("slot", s.id === on && "on")}
            onClick={() => onOpen(schedulePath(s))}
            testId="agenda-row"
          >
            <Line s={s} now={now} at={at} />
          </HeldSlot>
        ))}
      </div>
    </div>
  );
}

function Line({ s, now, at }: { s: Schedule; now: number; at: number }) {
  const { projects } = useProjects();
  const p = projects.find((x) => x.id === s.project);
  const live = s.recent.some(isLive);
  return (
    <>
      <Face look={lookOf(s.project, p?.avatar ?? "")} size={28} mood={live ? "work" : undefined} />
      <span className="grow tt">
        <span className="t-strong one">{s.name}</span>
        <span className="ts one">{p?.name}</span>
      </span>
      <span className="track" aria-hidden="true">
        <i className="now" style={left(at)} />
        {marksOf(s, now).map((m) => (
          <i key={m.at} className={cx("m", m.kind)} style={left(m.at)} />
        ))}
      </span>
      <span className={cx("nx num one", s.state === "paused" && "t3")}>{nextWords(s, now)}</span>
      <span className="rp one">{repeatWords(s)}</span>
    </>
  );
}
