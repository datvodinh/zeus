import type { ThreadVm } from "@app/client";
import { planOf, stateLine } from "./stateLine.ts";

/** A thread's line in rows and cards: led by the plan count in mono while it works through a plan. */
export function PlanLine({ t, line }: { t: ThreadVm; line?: string }) {
  const p = planOf(t);
  if (!p) return <>{line ?? stateLine(t)}</>;
  return (
    <>
      <span className="mono">{p.count}</span> · {p.step}
    </>
  );
}
