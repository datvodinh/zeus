import type { ThreadView } from "@app/client";
import { cx, Icon, type Look, useDesk, useLeave } from "@app/ui";
import { useEffect, useRef } from "react";
import { Face, work } from "../../components/glass/index.ts";
import { workIn } from "../../components/thread/doing.ts";
import { stateOf } from "../../components/thread/state.ts";
import { stepOf } from "./plan.ts";

export function PlanPanel({ tv, look, onClose }: { tv: ThreadView; look: Look; onClose: () => void }) {
  const wide = useDesk();
  const dim = useRef<HTMLDivElement>(null);
  const box = useRef<HTMLDivElement>(null);
  useLeave(dim, 200);
  useLeave(box, 200);
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || e.defaultPrevented) return;
      e.preventDefault();
      onClose();
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [onClose]);
  const at = stepOf(tv)?.at ?? 0;
  const is = tv.thread && stateOf(tv.thread);
  const busy = is === "busy";
  return (
    <>
      <div ref={dim} className={cx("dim", wide && "clear")} aria-hidden="true" onPointerDown={onClose} />
      <div ref={box} className="glass plan" role="dialog" aria-label="Plan" data-testid="plan-panel">
        {tv.plan.map((s, i) => {
          const done = is === "done" || s.state === "done";
          const now = !done && i + 1 === at;
          return (
            <div
              key={i}
              className={done ? "t3" : now ? "now" : "t2"}
              data-testid="plan-step"
              data-state={done ? "done" : now ? "now" : "todo"}
            >
              {!wide && (
                <span className="mark">
                  {done ? (
                    <Icon name="check" size={17} weight={2.4} />
                  ) : now && s.state === "failed" ? (
                    <Icon name="x" size={16} weight={2.8} className="red" />
                  ) : now ? (
                    <Face look={look} mood={busy ? work[workIn(s.text)].mood : undefined} />
                  ) : (
                    <i />
                  )}
                </span>
              )}
              <span className="grow">{s.text}</span>
              {wide && done && <Icon name="check" size={14} weight={2.4} />}
              {wide && now && busy && <Face look={look} mood={work[workIn(s.text)].mood} />}
            </div>
          );
        })}
      </div>
    </>
  );
}
