import { cx, Icon, Unfold } from "@app/ui";
import { type ReactNode, useState } from "react";
import { unfolding } from "../../hooks/page/useStickToBottom.ts";

/** What a thread sent to its project, on the thread's own page. */
export function Relay({ children }: { children: ReactNode }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button
        type="button"
        className={cx("quiet flush", open && "on")}
        aria-expanded={open}
        onClick={(e) => {
          unfolding(e.currentTarget);
          setOpen(!open);
        }}
        data-testid="relay-sent"
      >
        <span className="one">Sent to the project</span>
        <Icon name="chevR" size={11} weight={2.8} />
      </button>
      <Unfold open={open} className="under-line">
        <div className="told">
          <div className="voice" data-testid="relay-body">
            {children}
          </div>
        </div>
      </Unfold>
    </>
  );
}
