import type { ThreadView } from "@app/client";
import { Button, useDesk } from "@app/ui";
import { threadAct } from "../../feed/actions/threadMenu.ts";
import { useClient } from "../../hooks/useClient.ts";
import { nice } from "../../lib/format.ts";
import { stepWords } from "./plan.ts";

export function FailedCard({ tv, onDetails }: { tv: ThreadView; onDetails: () => void }) {
  const c = useClient();
  const wide = useDesk();
  const t = tv.thread;
  if (!t) return null;
  const step = stepWords(tv);
  return (
    <div className="card askcard" data-testid="thread-failed">
      <div className="words">
        <b className="t-name">{nice(t.reason) || "It failed"}</b>
        {step && <span className="t-sub t2">At {step}</span>}
        {t.fix && <span className="t-sub t2">{nice(t.fix)}</span>}
      </div>
      <div className={wide ? "arow" : "pair"}>
        {wide && <span className="grow" />}
        <Button onClick={onDetails} testId="failed-details">
          Details
        </Button>
        <Button main onClick={() => void threadAct(c, t.id, "retry")} testId="retry">
          Run Again
        </Button>
      </div>
    </div>
  );
}
