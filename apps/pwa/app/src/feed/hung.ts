import type { Row } from "./calls/group.ts";

/** Rows the chat draws nothing for: they do not come between a message and the thread line under it. */
const silent = (r: Row) =>
  r.type === "thought" ||
  r.type === "tool" ||
  r.type === "calls" ||
  r.type === "turnEnd" ||
  (r.type === "approval" && r.approval.status !== "pending");

/** The thread lines right under the coordinator's message that started them, or under another such line: each
 * hangs from the bubble above instead of standing alone. `asking` are threads whose open question has the line. */
export function hungLines(rows: Row[], asking: ReadonlySet<string>): Set<string> {
  const out = new Set<string>();
  let above: Row | undefined;
  for (const r of rows) {
    if (silent(r)) continue;
    if (r.type === "thread" && asking.has(r.thread.id)) continue;
    const under = above?.type === "message" ? above.author === "coordinator" : !!above && out.has(above.id);
    if (r.type === "thread" && under) out.add(r.id);
    above = r;
  }
  return out;
}
