import type { ThreadView } from "@app/client";
import { Dock, type Down } from "../../components/chrome/Dock.tsx";
import { ModelCapsule } from "../../components/form/ModelChoice.tsx";
import { quoteWords } from "../../components/git/index.ts";
import { BoxLine } from "../../feed/actions/BoxLine.tsx";
import { MessageBox } from "../../feed/actions/MessageBox.tsx";
import { threadAct } from "../../feed/actions/threadMenu.ts";
import { useClient } from "../../hooks/useClient.ts";
import { holdQuote, useQuote } from "../../lib/quotes.ts";
import { toast } from "../../lib/toast.ts";
import { modelPick } from "./modelPick.ts";

export function ThreadDock({ id, tv, scroll }: { id: string; tv: ThreadView; scroll: Down }) {
  const c = useClient();
  const quote = useQuote(id);
  const t = tv.thread;
  const send = async (text: string, replyTo = "") => {
    try {
      await c.request("threadSend", { thread: id, text, quote, ...(replyTo && { replyTo }) });
      holdQuote(id, null);
    } catch (e) {
      toast((e as Error).message);
      throw e;
    }
  };
  const pick = t && modelPick(c, t);
  const runs = !!t?.active && t.state === "working";
  return (
    <Dock scroll={scroll}>
      <MessageBox
        stream={`thread:${id}`}
        send={send}
        lead={
          quote && (
            <BoxLine testId="quote-chip" cancelId="quote-drop" onCancel={() => holdQuote(id, null)}>
              {quoteWords(quote)}
            </BoxLine>
          )
        }
        onStop={runs ? () => void threadAct(c, id, "stop") : undefined}
        accessory={pick && <ModelCapsule {...pick} />}
      />
    </Dock>
  );
}
