import type { ApprovalVm, LoginVm } from "@app/client";
import { InboxGroup, InboxRow, SwipeDelete } from "@app/ui";
import { useEffect } from "react";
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
import { deleteWithUndo, forgetDeletes, undoDelete, useDeletes } from "./deletes.ts";
import { type Resolve, useHeld } from "./held.ts";
import { MessageDetail } from "./MessageDetail.tsx";
import { actionText, consequence, loginName, monoActions, threadWord } from "./words.ts";

/** After a decision, back to the list. */
function done() {
  navigate("/inbox", true);
}

/** Inbox (design system 3): questions under "Needs you", then Setup (sign-ins, steps that wait for you). A question
 * or a step can be deleted (design system 64): it folds to "Deleted · Undo" and is sent five seconds later. */
export function InboxScreen({ id: target }: { id?: string }) {
  const c = useClient();
  const wide = useWide();
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  // A Sign In item is opened in place in the list: it has no page of its own.
  const signIn = inbox.logins.find((l) => l.id === target)?.id;
  const id = signIn ? undefined : target;
  const held = useHeld();
  const deletes = useDeletes();
  const now = useNow(30000);
  // A step that asks has its question here; its head opens the step's page (Hold to Approve, Ask Why).
  const stepOf = (qid: string) => inbox.pending.find((a) => a.question === qid);
  const questions = inbox.questions.filter((x) => {
    const a = stepOf(x.id);
    return !(a && held.has(a.id)) && !deletes.gone(x.id);
  });
  const asked = new Set(inbox.questions.map((x) => x.id));
  // A step whose question is in the list is answered there; the rest wait under Setup.
  const setup = inbox.pending
    .filter((a) => !held.has(a.id) && !deletes.gone(a.id) && !(a.question && asked.has(a.question)))
    .toSorted((a, b) => b.createdMs - a.createdMs);
  const sel = id
    ? (inbox.pending.find((a) => a.id === id) ?? inbox.decided.find((a) => a.id === id))
    : undefined;
  const live = [...inbox.questions.map((x) => x.id), ...inbox.pending.map((a) => a.id)].join(" ");
  useEffect(() => forgetDeletes(new Set(live.split(" "))), [live]);
  const send: Resolve = (aid) => c.request("approvalResolve", { id: aid, decision: "allow", scope: "once" });
  const dismiss = (qid: string) => () =>
    deleteWithUndo(qid, () =>
      c.request("questionAnswer", { id: qid, answers: [], from: "inbox", dismiss: true }),
    );
  const deny = (aid: string) => () =>
    deleteWithUndo(aid, () => c.request("approvalResolve", { id: aid, decision: "deny", scope: "once" }));
  const row = (a: ApprovalVm) => (
    <SwipeDelete
      key={a.id}
      deleted={deletes.undoable(a.id)}
      onDelete={deny(a.id)}
      onUndo={() => undoDelete(a.id)}
    >
      <InboxRow
        project={a.projectName}
        thread={threadWord(a)}
        action={actionText(a)}
        actionMono={monoActions.has(a.action)}
        consequence={consequence(a)}
        age={age(a.createdMs, now)}
        onClick={() => navigate(`/inbox/${a.id}`)}
      />
    </SwipeDelete>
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
                  <span className="mono" data-age="">
                    {age(x.createdMs, now)}
                  </span>
                </>
              );
              return (
                <SwipeDelete
                  key={x.id}
                  deleted={deletes.undoable(x.id)}
                  onDelete={dismiss(x.id)}
                  onUndo={() => undoDelete(x.id)}
                >
                  <div className="inqitem" data-testid="inbox-question">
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
                </SwipeDelete>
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
