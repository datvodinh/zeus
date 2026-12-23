import type { Schedule } from "@app/protocol";
import { rhythmOf } from "../rhythm.ts";
import { isBad, isLive, ranAt } from "../words.ts";

export interface Mark {
  at: number;
  kind: "done" | "bad" | "next" | "later";
}

const MOST = 48;

export function dayStart(now: number): number {
  const d = new Date(now);
  return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
}

function comingToday(s: Schedule, now: number, end: number): number[] {
  const times = s.upcomingMs.map(Number).filter((ms) => ms > now);
  const [a, b] = times;
  const steady = ["every", "hourly"].includes(rhythmOf(s).repeat);
  if (steady && a !== undefined && b !== undefined)
    for (let t = (times.at(-1) ?? b) + (b - a); t < end && times.length < MOST; t += b - a) times.push(t);
  return times.filter((ms) => ms < end);
}

export function marksOf(s: Schedule, now: number): Mark[] {
  const start = dayStart(now);
  const end = dayStart(start + 30 * 3_600_000);
  const at = (ms: number) => (ms - start) / (end - start);
  const ran = s.recent
    .filter((r) => !isLive(r) && ranAt(r) >= start && ranAt(r) <= now)
    .map((r): Mark => ({ at: at(ranAt(r)), kind: isBad(r) ? "bad" : "done" }));
  if (s.state !== "active") return ran;
  const due = comingToday(s, now, end).map(
    (ms, i): Mark => ({ at: at(ms), kind: i === 0 ? "next" : "later" }),
  );
  return [...ran, ...due];
}
