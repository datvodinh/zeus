import type { ThreadVm } from "@app/client";
import { AnswerField, Button } from "@app/ui";
import { threadAct } from "../../feed/actions/threadMenu.ts";
import { Tuck } from "../../feed/question/Tuck.tsx";
import { useClient } from "../../hooks/useClient.ts";

export function Failed({
  t,
  send,
  onTuck,
}: {
  t: ThreadVm;
  send: (text: string) => Promise<void>;
  onTuck: () => void;
}) {
  const c = useClient();
  return (
    <div className="ask" data-testid="thread-failed">
      <div className="words">
        {t.reason && (
          <div className="from">
            <span className="red two">{t.reason}</span>
          </div>
        )}
        <div className="q">Run it again?</div>
        {t.fix && <div className="t-sub t2">{t.fix}</div>}
      </div>
      <div className="arow">
        <AnswerField placeholder="Tell it what to do" onSend={send} testId="failed-text" />
        <Button onClick={() => void threadAct(c, t.id, "resolve")} testId="resolve-capsule">
          Resolve
        </Button>
        <Button main onClick={() => void threadAct(c, t.id, "retry")} testId="retry">
          Run Again
        </Button>
      </div>
      <Tuck onTuck={onTuck} />
    </div>
  );
}
