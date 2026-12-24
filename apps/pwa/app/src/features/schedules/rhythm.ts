import type { Schedule } from "@app/protocol";
import { count } from "../../lib/format.ts";

export type Repeat = "hourly" | "daily" | "weekdays" | "weekly" | "every" | "cron" | "once";

export interface Rhythm {
  repeat: Repeat;
  time: string;
  day: string;
  every: string;
  cron: string;
}

export const daily: Rhythm = { repeat: "daily", time: "08:00", day: "1", every: "15m", cron: "0 8 * * *" };

export const days = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

export const everies = ["5m", "15m", "30m", "1h", "2h", "6h", "12h"];

const number = /^\d+$/;
const two = (n: string) => n.padStart(2, "0");

export function rhythmOf(s: Pick<Schedule, "cron" | "every" | "atMs">): Rhythm {
  if (s.atMs) return { ...daily, repeat: "once" };
  if (s.every) return { ...daily, repeat: "every", every: s.every };
  const own: Rhythm = { ...daily, repeat: "cron", cron: s.cron };
  const [m = "", h = "", date, month, on = "", ...rest] = s.cron.trim().split(/\s+/);
  if (rest.length > 0 || !number.test(m) || date !== "*" || month !== "*") return own;
  if (h === "*" && on === "*") return { ...own, repeat: "hourly", time: `00:${two(m)}` };
  if (!number.test(h)) return own;
  const time = `${two(h)}:${two(m)}`;
  if (on === "*") return { ...own, repeat: "daily", time };
  if (on === "1-5") return { ...own, repeat: "weekdays", time };
  return /^[0-7]$/.test(on) ? { ...own, repeat: "weekly", time, day: String(Number(on) % 7) } : own;
}

export function timesOf(r: Rhythm): { cron: string; every: string } {
  if (r.repeat === "every") return { cron: "", every: r.every };
  if (r.repeat === "cron") return { cron: r.cron.trim(), every: "" };
  const [h = 0, m = 0] = r.time.split(":").map(Number);
  if (r.repeat === "hourly") return { cron: `${m} * * * *`, every: "" };
  const on = r.repeat === "weekdays" ? "1-5" : r.repeat === "weekly" ? r.day : "*";
  return { cron: `${m} ${h} * * ${on}`, every: "" };
}

export function spanWords(every: string): string {
  const [, h = "", m = ""] = /^(?:(\d+)h)?(?:(\d+)m)?/.exec(every) ?? [];
  if (Number(h) === 1 && !Number(m)) return "hour";
  return (
    [Number(h) ? count(Number(h), "hour") : "", Number(m) ? `${m} min` : ""].filter(Boolean).join(" ") ||
    every
  );
}

export function repeatWords(s: Schedule): string {
  const r = rhythmOf(s);
  switch (r.repeat) {
    case "hourly":
      return "Every hour";
    case "daily":
      return "Every day";
    case "weekdays":
      return "Weekdays";
    case "weekly":
      return `Every ${days[Number(r.day)] ?? "week"}`;
    case "every":
      return `Every ${spanWords(r.every)}`;
    case "once":
      return "Once";
    case "cron":
      return s.label || s.cron;
  }
}

export const takesTime = (r: Rhythm) =>
  r.repeat === "daily" || r.repeat === "weekdays" || r.repeat === "weekly";
