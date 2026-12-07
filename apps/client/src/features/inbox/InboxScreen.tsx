import type { ApprovalVm, LoginVm } from "@app/client";
import { InboxGroup, InboxRow } from "@app/ui";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { Mochi } from "../../components/mochi/Mochi.tsx";
import { QuestionPanel } from "../../feed/QuestionPanel.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { useWide } from "../../hooks/useWide.ts";
import { age } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { Detail } from "./ApprovalDetail.tsx";
import { type Resolve, useHeld } from "./held.ts";
import { MessageDetail } from "./MessageDetail.tsx";
import { actionText, consequence, loginName, monoActions, threadWord } from "./words.ts";

/** After a decision, back to the list. */
function done() {
  navigate("/inbox", true);
}

/**
 * Inbox (design system 3, as the iPhone and the Mac draw it): the open questions under "Needs you", each with its
 * project and thread above its panel, then Setup: sign-ins to finish and the steps that wait for you without a
 * question. One column; a setup step opens its page with the exact action, Approve, Deny and Ask Why.
 */
export function InboxScreen({ id: target }: { id?: string }) {
  const c = useClient();
  const wide = useWide();
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  // A Sign In item is opened in place in the list: it has no page of its own.
  const signIn = inbox.logins.find((l) => l.id === target)?.id;
  const id = signIn ? undefined : target;
  const held = useHeld();
  const now = useNow(30000);
  // A step that asks has its question here; its head opens the step's page (Hold to Approve, Ask Why).
  const stepOf = (qid: string) => inbox.pending.find((a) => a.question === qid);
  const questions = inbox.questions.filter((x) => {
    const a = stepOf(x.id);
    return !(a && held.has(a.id));
  });
  const asked = new Set(inbox.questions.map((x) => x.id));
  // A step whose question is in the list is answered there; the rest wait under Setup.
  const setup = inbox.pending
    .filter((a) => !held.has(a.id) && !(a.question && asked.has(a.question)))
    .toSorted((a, b) => b.createdMs - a.createdMs);
  const sel = id
    ? (inbox.pending.find((a) => a.id === id) ?? inbox.decided.find((a) => a.id === id))
    : undefined;
  const send: Resolve = (aid) => c.request("approvalResolve", { id: aid, decision: "allow", scope: "once" });
  const row = (a: ApprovalVm) => (
    <InboxRow
      key={a.id}
      project={a.projectName}
      thread={threadWord(a)}
      action={actionText(a)}
      actionMono={monoActions.has(a.action)}
      consequence={consequence(a)}
      age={age(a.createdMs, now)}
      onClick={() => navigate(`/inbox/${a.id}`)}
    />
  );
  const loginRow = (l: LoginVm) => (
    <InboxRow
      key={l.id}
      project={l.machineName}
      thread=""
      action={`Sign in to ${loginName(l.harness)}${l.machine === "coordinator" ? " for the coordinator" : ""}`}
      consequence={l.code}
      age=""
      selected={l.id === signIn}
      open={{ label: "Open", onClick: () => window.open(l.url, "_blank", "noopener") }}
    />
  );
  if (sel)
    return (
      <>
        <Tbar title="" left={<Back to="/inbox" label="Inbox" />} />
        <div className="page-col" data-testid="approval-detail">
          {sel.action === "peer_message" ? (
            <MessageDetail key={sel.id} a={sel} held={held.has(sel.id)} onDone={done} />
          ) : (
            <Detail key={sel.id} a={sel} held={held.has(sel.id)} send={send} onDone={done} />
          )}
        </div>
      </>
    );
  const clear =
    inbox.loaded && setup.length === 0 && inbox.logins.length === 0 && inbox.questions.length === 0;
  return (
    <>
      <Tbar large={!wide} title="Inbox" />
      <div className="page-col inbox" data-testid="inbox-list">
        {clear && (
          <div className="empty-scene" data-testid="inbox-clear">
            <Mochi state="idle" size={200} />
            <b>Nothing needs you</b>
          </div>
        )}
        {questions.length > 0 && (
          <div className="inq" data-testid="inbox-questions">
            <div className="inhead">Needs you</div>
            {questions.map((x) => {
              const step = stepOf(x.id);
              const who = (
                <>
                  <span>
                    {[x.projectName, x.from === "coordinator" ? "Coordinator" : x.threadTitle]
                      .filter(Boolean)
                      .join(" · ")}
                  </span>
                  <span className="mono">{age(x.createdMs, now)}</span>
                </>
              );
              return (
                <div key={x.id} className="inqitem" data-testid="inbox-question">
                  {step ? (
                    <button
                      type="button"
                      className="inqwho"
                      onClick={() => navigate(`/inbox/${step.id}`)}
                      data-testid="inbox-row"
                    >
                      {who}
                    </button>
                  ) : (
                    <div className="inqwho">{who}</div>
                  )}
                  <QuestionPanel q={x} from="inbox" />
                </div>
              );
            })}
          </div>
        )}
        {(setup.length > 0 || inbox.logins.length > 0) && (
          <InboxGroup title="Setup">
            {inbox.logins.map(loginRow)}
            {setup.map(row)}
          </InboxGroup>
        )}
      </div>
    </>
  );
}
