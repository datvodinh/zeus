import type { ThreadView } from "@app/client";
import { type Is, lineOf, said, stateOf } from "../../components/thread/state.ts";
import { doneAt } from "../../lib/format.ts";

export interface Step {
  at: number;
  of: number;
}

const inHand = new Set(["now", "doing", "in_progress", "failed"]);

export function stepOf({ plan, thread }: Pick<ThreadView, "plan" | "thread">): Step | null {
  if (!thread || stateOf(thread) === "done") return null;
  if (!plan.length)
    return thread.planTotal > 0 ? { at: Math.max(1, thread.planNow), of: thread.planTotal } : null;
  const now = plan.findIndex((s) => inHand.has(s.state));
  const done = plan.filter((s) => s.state === "done").length;
  return { at: now >= 0 ? now + 1 : Math.min(done + 1, plan.length), of: plan.length };
}

export const stepWords = (tv: Pick<ThreadView, "plan" | "thread">): string =>
  tv.plan[(stepOf(tv)?.at ?? 0) - 1]?.text ?? "";

export const machineOf = (tv: Pick<ThreadView, "runs">): string => tv.runs.at(-1)?.machineName ?? "";

export function whereOf(tv: ThreadView): string {
  if (!tv.thread) return "";
  if (stateOf(tv.thread) === "paused") return "Paused";
  const on = machineOf(tv);
  const step = stepOf(tv);
  if (!step) return on && `On ${on}`;
  const words = `Step ${step.at} of ${step.of}`;
  return on ? `${words} on ${on}` : words;
}

export function statusOf(tv: Pick<ThreadView, "plan" | "thread" | "runs">, is: Is, now?: number): string {
  const t = tv.thread;
  if (!t) return "";
  const on = machineOf(tv);
  switch (is) {
    case "asks":
      return t.reason || said.asks;
    case "busy":
      return stepWords(tv) || lineOf(t, is);
    case "waits":
      return on ? lineOf(t, is) : "Waiting for a machine";
    case "paused":
      return said.paused;
    case "failed":
      return on ? `${said.failed} on ${on}` : said.failed;
    case "done":
      return t.state === "review_ready" ? "Ready for review" : doneAt(t.updatedMs, now);
  }
}
