const DAY = 86_400_000;
const sameDay = (a: Date, b: Date) => a.toDateString() === b.toDateString();

export const halves = () => document.documentElement.hasAttribute("data-halves");

function timeAt(hour: number, minute: number): string {
  if (!halves()) return `${hour}:${String(minute).padStart(2, "0")}`;
  return new Date(2000, 0, 1, hour, minute).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
}

export function clock(ms: number): string {
  if (!ms) return "";
  const d = new Date(ms);
  return timeAt(d.getHours(), d.getMinutes());
}

export function age(ms: number, now = Date.now()): string {
  const s = Math.max(0, Math.round((now - ms) / 1000));
  if (s < 60) return "now";
  const m = Math.round(s / 60);
  if (m < 60) return `${m} min`;
  const h = Math.round(m / 60);
  if (h < 24) return `${h} h`;
  return `${Math.round(h / 24)} d`;
}

export function mark(ms: number, now = Date.now()): string {
  return ms && sameDay(new Date(ms), new Date(now)) ? clock(ms) : dayTime(ms, now);
}

function dayWord(d: Date, now: number): string {
  if (sameDay(d, new Date(now))) return "Today";
  if (sameDay(d, new Date(now + DAY))) return "Tomorrow";
  if (sameDay(d, new Date(now - DAY))) return "Yesterday";
  if (Math.abs(d.getTime() - now) < 6 * DAY) return d.toLocaleDateString([], { weekday: "long" });
  return d.toLocaleDateString([], { month: "short", day: "numeric" });
}

export const nice = (words: string) => words.replaceAll("'", "’");

export const count = (n: number, one: string) => `${n} ${one}${n === 1 ? "" : "s"}`;

export const midway = (when: string) => when.replace(/^(Today|Tomorrow|Yesterday)\b/, (w) => w.toLowerCase());

export function plainTime(time: string): string {
  const [hour = 0, minute = 0] = time.split(":").map(Number);
  return timeAt(hour, minute);
}

export function readTime(text: string): string | undefined {
  const m = /^\s*(\d{1,2})(?:[:.h ]?(\d{2}))?\s*(?:([ap])\.?m?\.?)?\s*$/i.exec(text);
  if (!m) return undefined;
  const half = m[3]?.toLowerCase();
  const said = Number(m[1]);
  const hour = half ? (said % 12) + (half === "p" ? 12 : 0) : said;
  const minute = Number(m[2] ?? 0);
  if (hour > 23 || minute > 59 || (half && said > 12)) return undefined;
  return `${String(hour).padStart(2, "0")}:${String(minute).padStart(2, "0")}`;
}

export function dayTime(ms: number, now = Date.now()): string {
  return ms ? `${dayWord(new Date(ms), now)} ${clock(ms)}` : "";
}

export function doneAt(ms: number, now = Date.now()): string {
  if (!ms) return "Done";
  const d = new Date(ms);
  return sameDay(d, new Date(now)) ? `Done at ${clock(ms)}` : `Done ${midway(dayWord(d, now))}`;
}

export function minutesLeft(ms: number, now = Date.now()): string {
  const m = Math.max(0, Math.round((ms - now) / 60000));
  return m >= 60 ? `${Math.round(m / 60)} h left` : `${m} min left`;
}

export function when(ms: number, now = Date.now()): string {
  if (!ms) return "";
  const d = new Date(ms);
  if (sameDay(d, new Date(now))) return clock(ms);
  if (now - ms < 6 * DAY) return d.toLocaleDateString([], { weekday: "short" });
  return d.toLocaleDateString([], { month: "short", day: "numeric" });
}

export function took(ms: number): string {
  const s = Math.max(1, Math.round(ms / 1000));
  if (s < 60) return `${s} s`;
  const m = Math.round(s / 60);
  if (m < 60) return `${m} min`;
  return m % 60 ? `${Math.floor(m / 60)} h ${m % 60} min` : `${m / 60} h`;
}
