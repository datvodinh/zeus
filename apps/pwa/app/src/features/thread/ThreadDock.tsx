import type { QuestionVm, ThreadView } from "@app/client";
import type { ReactNode } from "react";
import { Dock, type Down } from "../../components/chrome/Dock.tsx";
import { ModelCapsule } from "../../components/form/ModelChoice.tsx";
import { quoteWords } from "../../components/git/index.ts";
import { stateOf } from "../../components/thread/state.ts";
import { BoxLine } from "../../feed/actions/BoxLine.tsx";
import { MessageBox } from "../../feed/actions/MessageBox.tsx";
import { threadAct } from "../../feed/actions/threadMenu.ts";
import { AskOr } from "../../feed/question/AskOr.tsx";
import { BoxOr } from "../../feed/question/BoxOr.tsx";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useClient } from "../../hooks/useClient.ts";
import { holdQuote, useQuote } from "../../lib/quotes.ts";
import { toast } from "../../lib/toast.ts";
import { Failed } from "./Failed.tsx";
import { modelPick } from "./modelPick.ts";

export function ThreadDock({
  id,
  tv,
  open,
  scroll,
}: {
  id: string;
  tv: ThreadView;
  open: QuestionVm[];
  scroll: Down;
}) {
  const c = useClient();
  const wide = useWideWindow();
  const quote = useQuote(id);
  const t = tv.thread;
  const stream = `thread:${id}`;
  const send = async (text: string, replyTo = "") => {
    try {
      await c.request("threadSend", { thread: id, text, quote, ...(replyTo && { replyTo }) });
      holdQuote(id, null);
    } catch (e) {
      toast((e as Error).message);
      throw e;
    }
  };
  const pick = wide && t ? modelPick(c, t) : undefined;
  const runs = !!t?.active && t.state === "working";
  const box = (tucked: ReactNode) => (
    <MessageBox
      stream={stream}
      send={send}
      lead={
        (tucked || quote) && (
          <>
            {tucked}
            {quote && (
              <BoxLine testId="quote-chip" cancelId="quote-drop" onCancel={() => holdQuote(id, null)}>
                {quoteWords(quote)}
              </BoxLine>
            )}
          </>
        )
      }
      onStop={runs ? () => void threadAct(c, id, "stop") : undefined}
      accessory={pick && <ModelCapsule {...pick} />}
    />
  );
  return (
    <Dock scroll={scroll}>
      {t && stateOf(t) === "failed" ? (
        <BoxOr
          id="failed"
          stream={stream}
          line={t.reason || "It failed"}
          renderAsk={(onTuck) => <Failed t={t} send={send} onTuck={onTuck} />}
        >
          {box}
        </BoxOr>
      ) : (
        <AskOr open={open} stream={stream} from="thread">
          {box}
        </AskOr>
      )}
    </Dock>
  );
}
