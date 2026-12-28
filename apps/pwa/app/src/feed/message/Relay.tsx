import { Button, cx, Icon, Unfold } from "@app/ui";
import { type ReactNode, useState } from "react";
import { unfolding } from "../../hooks/page/useStickToBottom.ts";
import { navigate } from "../../lib/router.ts";

export function Relay({
  thread,
  title,
  flush,
  children,
}: {
  thread: string;
  title: string;
  flush?: boolean;
  children: ReactNode;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button
        type="button"
        className={cx("quiet", flush && "flush", open && "on")}
        aria-expanded={open}
        onClick={(e) => {
          unfolding(e.currentTarget);
          setOpen(!open);
        }}
        data-testid="relay-sent"
      >
        <span className="one">{thread ? `Told ${title || "the thread"}` : "Sent to the project"}</span>
        <Icon name="chevR" size={11} weight={2.8} />
      </button>
      <Unfold open={open} className="under-line">
        <div className="told">
          <div className="voice" data-testid="relay-body">
            {children}
          </div>
          {thread && (
            <Button small onClick={() => navigate(`/t/${thread}`)} testId="relay-open">
              Open Thread
            </Button>
          )}
        </div>
      </Unfold>
    </>
  );
}
