import type { ThreadView } from "@app/client";
import { ChecklistPin } from "@app/ui";
import { useEffect, useRef, useState } from "react";
import { ThreadIcon } from "../../components/thread/ThreadIcon.tsx";
import { planCount } from "./planCount.ts";

/** A thread's capsule and the plan under it (design system 69): the thread's icon, its title and the step it is on
 * ("2/5"). A click drops the plan's steps from under the capsule, which stays as it is; the capsule again, a click
 * outside or Escape closes them. Whether it is open is kept here, so opening it draws nothing of the conversation. */
export function PlanCapsule({ tv }: { tv: ThreadView }) {
  const t = tv.thread;
  const root = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState(false);
  const has = tv.plan.length > 0;
  const shown = open && has;

  useEffect(() => {
    if (!shown) return;
    const outside = (e: PointerEvent) => {
      if (!root.current?.contains(e.target as Node)) setOpen(false);
    };
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("pointerdown", outside);
    document.addEventListener("keydown", key);
    return () => {
      document.removeEventListener("pointerdown", outside);
      document.removeEventListener("keydown", key);
    };
  }, [shown]);

  const count = t
    ? planCount(
        tv.plan.map((s) => s.state),
        t.rested,
        t.planNow,
        t.planTotal,
      )
    : "";
  const inside = (
    <>
      {t && <ThreadIcon t={t} />}
      <b data-testid="title">{t?.title ?? ""}</b>
      {count && <small data-testid="plan-count">{count}</small>}
    </>
  );
  if (!has)
    return (
      <span className="tcap glass" data-testid="thread-capsule">
        {inside}
      </span>
    );
  return (
    <div className="tplan-at" ref={root}>
      <button
        type="button"
        className="tcap glass"
        aria-expanded={shown}
        onClick={() => setOpen(!open)}
        data-testid="thread-capsule"
      >
        {inside}
      </button>
      <div className="tplan glass" data-open={shown} inert={!shown} data-testid="plan-panel">
        <ChecklistPin steps={tv.plan} rested={t?.rested} />
      </div>
    </div>
  );
}
