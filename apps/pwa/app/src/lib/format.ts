export function clock(ms: number): string {
  if (!ms) return "";
  return new Date(ms).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
}

export function age(ms: number, now = Date.now()): string {
  const s = Math.max(0, Math.round((now - ms) / 1000));
  if (s < 60) return "now";
  const m = Math.round(s / 60);
  if (m < 60) return `${m}m`;
  const h = Math.round(m / 60);
  if (h < 24) return `${h}h`;
  return `${Math.round(h / 24)}d`;
}

/** A time mark, as the Apple apps write one: the clock time today, "Yesterday" or the day before it otherwise. */
export function mark(ms: number, now = Date.now()): string {
  if (!ms) return "";
  const d = new Date(ms);
  const t = clock(ms);
  if (d.toDateString() === new Date(now).toDateString()) return t;
  if (d.toDateString() === new Date(now - 86400000).toDateString()) return `Yesterday ${t}`;
  return `${d.toLocaleDateString([], { day: "numeric", month: "short" })} ${t}`;
}

export function dayTime(ms: number, now = Date.now()): string {
  if (!ms) return "";
  const d = new Date(ms);
  const t = clock(ms);
  const today = new Date(now);
  const sameDay = d.toDateString() === today.toDateString();
  const tomorrow = new Date(now + 86400000).toDateString() === d.toDateString();
  const yesterday = new Date(now - 86400000).toDateString() === d.toDateString();
  if (sameDay) return d.getHours() >= 18 ? `Tonight ${t}` : `Today, ${t}`;
  if (tomorrow) return `Tomorrow ${t}`;
  if (yesterday) return `Yesterday, ${t}`;
  return `${d.toLocaleDateString([], { month: "short", day: "numeric" })}, ${t}`;
}

export function minutesLeft(ms: number, now = Date.now()): string {
  const m = Math.max(0, Math.round((ms - now) / 60000));
  return m >= 60 ? `${Math.round(m / 60)} h left` : `${m} min left`;
}

export function initials(name: string): string {
  const p = name.trim().split(/\s+/);
  return ((p[0]?.[0] ?? "") + (p[1]?.[0] ?? p[0]?.[1] ?? "")).toUpperCase();
}
