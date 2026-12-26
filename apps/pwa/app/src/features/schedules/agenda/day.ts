import type { Schedule, ScheduleRun } from "@app/protocol";
import { isBad, isLive, ranAt } from "../words.ts";

const DAY = 86_400_000;

export interface Slot {
  id: string;
  ms: number;
  s: Schedule;
  run?: ScheduleRun;
}

export interface Agenda {
  waits: Slot[];
  past: Slot[];
  next: Slot[];
  later: { head: string; slots: Slot[] }[];
}

const sameDay = (a: number, b: number) => new Date(a).toDateString() === new Date(b).toDateString();

function headOf(ms: number, now: number): string {
  if (sameDay(ms, now + DAY)) return "Tomorrow";
  const d = new Date(ms);
  if (ms - now < 6 * DAY) return d.toLocaleDateString([], { weekday: "long" });
  return d.toLocaleDateString([], { weekday: "long", month: "long", day: "numeric" });
}

function pastOf(s: Schedule, now: number): Slot | undefined {
  const run = s.recent.find((r) => isLive(r) || (ranAt(r) <= now && (sameDay(ranAt(r), now) || isBad(r))));
  if (!run || (!isLive(run) && now - ranAt(run) > DAY)) return undefined;
  if (run !== s.recent[0] && isBad(run) && !sameDay(ranAt(run), now)) return undefined;
  return { id: `r:${run.id}`, ms: Number(isLive(run) ? run.startedMs || run.forMs : ranAt(run)), s, run };
}

export function agendaOf(list: Schedule[], now: number): Agenda {
  const byTime = (a: Slot, b: Slot) => a.ms - b.ms || a.s.name.localeCompare(b.s.name);
  const due = list.flatMap((s) => {
    if (s.state !== "active") return [];
    const times = [...new Set([...s.upcomingMs, s.nextRunMs].map(Number))].filter((ms) => ms > now);
    const firsts = times
      .toSorted((a, b) => a - b)
      .filter((ms, i, all) => i === 0 || !sameDay(ms, all[i - 1] as number));
    return firsts.map((ms): Slot => ({ id: `n:${s.id}:${ms}`, ms, s }));
  });
  const next = due.filter((x) => sameDay(x.ms, now)).toSorted(byTime);
  const days = new Map<string, Slot[]>();
  for (const x of due.filter((d) => !sameDay(d.ms, now)).toSorted(byTime)) {
    const head = headOf(x.ms, now);
    days.set(head, [...(days.get(head) ?? []), x]);
  }
  return {
    waits: list.filter((s) => s.state === "pending_approval").map((s) => ({ id: `w:${s.id}`, ms: 0, s })),
    past: list.flatMap((s) => pastOf(s, now) ?? []).toSorted(byTime),
    next,
    later: [...days].map(([head, slots]) => ({ head, slots })),
  };
}
