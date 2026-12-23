import type { ThreadView } from "@app/client";
import { cx, Icon, type Look, useLeave } from "@app/ui";
import { useEffect, useRef } from "react";
import { Face, work } from "../../components/glass/index.ts";
import { workIn } from "../../components/thread/doing.ts";
import { stateOf } from "../../components/thread/state.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { stepOf } from "./plan.ts";

export function PlanPanel({ tv, look, onClose }: { tv: ThreadView; look: Look; onClose: () => void }) {
  const wide = useWideWindow();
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
  const busy = !!tv.thread && stateOf(tv.thread) === "busy";
  return (
    <>
      <div ref={dim} className={cx("dim", wide && "clear")} aria-hidden="true" onPointerDown={onClose} />
      <div ref={box} className="glass plan" role="dialog" aria-label="Plan" data-testid="plan-panel">
        {tv.plan.map((s, i) => {
          const done = s.state === "done";
          const now = !done && i + 1 === at;
          return (
            <div
              key={i}
              className={done ? "t3" : now ? "now" : "t2"}
              data-testid="plan-step"
              data-state={done ? "done" : now ? "now" : "todo"}
            >
              <span className="grow">{s.text}</span>
              {done && <Icon name="check" size={wide ? 14 : 17} weight={2.4} />}
              {now && busy && <Face look={look} mood={work[workIn(s.text)].mood} />}
            </div>
          );
        })}
      </div>
    </>
  );
}
