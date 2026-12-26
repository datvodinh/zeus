import { clock } from "../format.ts";

/** When a backup was made, as the Backup rows say it: "03:40" today, "Yesterday 15:00", else the day. */
export function backupTime(ms: number, now = Date.now()): string {
  if (!ms) return "";
  const d = new Date(ms);
  if (d.toDateString() === new Date(now).toDateString()) return clock(ms);
  if (d.toDateString() === new Date(now - 86400000).toDateString()) return `Yesterday ${clock(ms)}`;
  return d.toLocaleDateString([], { month: "short", day: "numeric" });
}

/** The words of a phrase as typed so far. */
export const wordsOf = (text: string) => text.trim().split(/\s+/).filter(Boolean);
