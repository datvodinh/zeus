import type { ApprovalVm } from "@app/client";
import { Button, type Look } from "@app/ui";
import { type ReactNode, useRef } from "react";
import { AskFrom } from "../../feed/question/AskFrom.tsx";
import { useAskKeys } from "../../feed/question/useAskKeys.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useClient, useConnection } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { isApple } from "../../lib/window/appearance.ts";
import { factLines, stepWords } from "./words.ts";

export type Decide = (decision: "allow" | "deny", scope?: "once" | "conversation") => void;

const quiet = new Set(["pair", "peer_message", "repository_change"]);

export function StepAsk({
  a,
  who,
  look,
  at,
  decide,
}: {
  a: ApprovalVm;
  who?: ReactNode;
  look?: Look;
  at?: ReactNode;
  decide: Decide;
}) {
  const wide = useWideWindow();
  const away = useConnection() !== "open";
  const box = useRef<HTMLDivElement>(null);
  const w = stepWords(a);
  const facts = quiet.has(a.action) ? [] : factLines(a.facts);
  const long = Math.max(0, ...facts.map((f) => f.k.length)) + 2;
  useAskKeys(box, wide && !away, {
    count: 0,
    choose: () => {},
    yes: () => decide("allow"),
    no: () => decide("deny"),
  });
  const key = isApple() ? "⌘" : "Ctrl ";
  const buttons = (
    <>
      <Button disabled={away} onClick={() => decide("deny")} testId="deny">
        {w.no}
        <span className="hint">{key}⌫</span>
      </Button>
      <Button main disabled={away} onClick={() => decide("allow")} testId="approve">
        {w.yes}
        <span className="hint">{key}↩</span>
      </Button>
    </>
  );
  const more =
    a.action === "peer_message" ? (
      <Button
        clear
        disabled={away}
        onClick={() => decide("allow", "conversation")}
        testId="allow-conversation"
      >
        Allow This Conversation
      </Button>
    ) : (
      !quiet.has(a.action) && <AskWhy a={a} away={away} />
    );
  return (
    <div className="ask" ref={box} data-testid="step-ask">
      <div className="words">
        <AskFrom look={look} who={who} at={at} />
        <div className="q" data-testid="item-title">
          {w.q}
        </div>
        {w.says && <div className="t-sub t2">{w.says}</div>}
      </div>
      {w.told && (
        <div className="told" data-testid="message-text">
          {w.told}
        </div>
      )}
      {w.code && (
        <div className="code-big" data-testid="fingerprint">
          {w.code}
        </div>
      )}
      {w.cmd && (
        <div className="cmd" data-testid="command">
          {w.cmd}
        </div>
      )}
      {facts.length > 0 && (
        <div className="cmd" data-testid="facts">
          {facts.map((f) => `${f.k.padEnd(long)}${f.v}`).join("\n")}
        </div>
      )}
      {wide ? (
        <div className="arow">
          {more}
          <span className="grow" />
          {buttons}
        </div>
      ) : (
        <>
          <div className="pair">{buttons}</div>
          {more && <div className="also">{more}</div>}
        </>
      )}
    </div>
  );
}

function AskWhy({ a, away }: { a: ApprovalVm; away: boolean }) {
  const c = useClient();
  if (!a.thread && !a.project) return null;
  const ask = async () => {
    const text = `Why do you need this: ${a.detail || a.action}?`;
    try {
      if (a.thread) await c.request("threadSend", { thread: a.thread, text });
      else await c.request("chatSend", { project: a.project, text });
      navigate(a.thread ? `/t/${a.thread}` : `/p/${a.project}`);
    } catch (e) {
      toast((e as Error).message);
    }
  };
  return (
    <Button clear disabled={away} onClick={() => void ask()} testId="ask-why">
      Ask Why
    </Button>
  );
}
