import type { ThreadVm } from "@app/client";
import { AnswerField, Button } from "@app/ui";
import { threadAct } from "../../feed/actions/threadMenu.ts";
import { Tuck } from "../../feed/question/Tuck.tsx";
import { useWideWindow } from "../../hooks/page/useWide.ts";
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
  const wide = useWideWindow();
  const field = <AnswerField placeholder="Tell it what to do" onSend={send} testId="failed-text" />;
  const buttons = (
    <>
      <Button onClick={() => void threadAct(c, t.id, "resolve")} testId="resolve-capsule">
        Resolve
      </Button>
      <Button main onClick={() => void threadAct(c, t.id, "retry")} testId="retry">
        Run Again
      </Button>
    </>
  );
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
      {wide ? (
        <div className="arow">
          {field}
          {buttons}
        </div>
      ) : (
        <>
          <div className="pair">{buttons}</div>
          {field}
        </>
      )}
      <Tuck onTuck={onTuck} />
    </div>
  );
}
