import type { ApprovalVm, LoginVm } from "@app/client";
import { InboxGroup, InboxRow } from "@app/ui";
import { useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { Mochi } from "../../components/mochi/Mochi.tsx";
import { QuestionPanel } from "../../feed/QuestionPanel.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { useWide } from "../../hooks/useWide.ts";
import { age } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { Detail } from "./ApprovalDetail.tsx";
import { approveWithUndo, held, type Resolve, useHeld } from "./held.ts";
import { MessageDetail } from "./MessageDetail.tsx";
import { PasteCode } from "./PasteCode.tsx";
import { actionText, consequence, loginName, monoActions, threadWord } from "./words.ts";

// Inbox: the only place approvals happen. Groups Production, Sign In, Messages and Dev; the detail has the exact action,
// Hold to Approve with the passkey for production, Approve for dev, Deny, Ask Why, Always Allow with a rule.
export function InboxScreen({ id: target }: { id?: string }) {
  const c = useClient();
  const wide = useWide();
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  // A Sign In item is opened in place in the list: it has no detail pane.
  const signIn = inbox.logins.find((l) => l.id === target)?.id;
  const id = signIn ? undefined : target;
  const held = useHeld();
  const [q, setQ] = useState("");
  const now = useNow(30000);
  const match = (a: ApprovalVm) =>
    !q || `${a.projectName} ${a.threadTitle} ${a.detail} ${a.action}`.toLowerCase().includes(q.toLowerCase());
  const pending = inbox.pending
    .filter((a) => !held.has(a.id) && match(a))
    .sort((a, b) => b.createdMs - a.createdMs);
  const messages = pending.filter((a) => a.action === "peer_message");
  const asks = pending.filter((a) => a.action !== "peer_message");
  const prod = asks.filter((a) => a.env === "prod");
  const staging = asks.filter((a) => a.env === "staging");
  const dev = asks.filter((a) => a.env !== "prod" && a.env !== "staging");
  const ordered = [...prod, ...staging, ...messages, ...dev];
  // Questions from agents and the coordinator; a confirmation (from policy) is its approval row above.
  const questions = inbox.questions.filter(
    (x) =>
      x.from !== "policy" &&
      (!q ||
        `${x.projectName} ${x.threadTitle} ${x.items.map((i) => i.prompt).join(" ")}`
          .toLowerCase()
          .includes(q.toLowerCase())),
  );
  const sel = id
    ? (inbox.pending.find((a) => a.id === id) ?? inbox.decided.find((a) => a.id === id))
    : wide
      ? ordered[0]
      : undefined;
  const send: Resolve = (aid) => c.request("approvalResolve", { id: aid, decision: "allow", scope: "once" });
  // After a decision, move to the next one in the list.
  const next = (after: string) => {
    const i = ordered.findIndex((a) => a.id === after);
    const n = ordered[i + 1] ?? ordered[i - 1];
    navigate(n && n.id !== after ? `/inbox/${n.id}` : "/inbox", true);
  };
  const row = (a: ApprovalVm) => (
    <InboxRow
      key={a.id}
      project={a.projectName}
      thread={threadWord(a)}
      action={actionText(a)}
      actionMono={monoActions.has(a.action)}
      consequence={consequence(a)}
      age={age(a.createdMs, now)}
      selected={sel?.id === a.id}
      onClick={() => navigate(`/inbox/${a.id}`)}
    />
  );
  const loginRow = (l: LoginVm) => (
    <div key={l.id}>
      <InboxRow
        project={l.machineName}
        thread=""
        action={`Sign in to ${loginName(l.harness)}${l.machine === "coordinator" ? " for the coordinator" : l.paste ? " for every machine" : ""}`}
        consequence={l.paste ? "Then paste the code the page shows" : l.code}
        age=""
        selected={l.id === signIn}
        open={{ label: "Open", onClick: () => window.open(l.url, "_blank", "noopener") }}
      />
      {l.paste && <PasteCode id={l.id} />}
    </div>
  );
  const showDetail = !!sel && (wide || !!id);
  return (
    <>
      <Tbar
        large={!wide && !id}
        title={!wide && id ? "" : "Inbox"}
        left={!wide && id && <Back to="/inbox" label="Inbox" />}
        right={<SearchField value={q} onChange={setQ} />}
      />
      <div className="mcols">
        <div
          className={`mlist ${!wide && id ? "hide-mob" : ""}`}
          style={{ width: 340 }}
          data-testid="inbox-list"
        >
          {inbox.loaded &&
            pending.length === 0 &&
            inbox.logins.length === 0 &&
            questions.length === 0 &&
            !q && (
              <div
                className="col"
                style={{ alignItems: "center", padding: "64px 0", gap: 12 }}
                data-testid="inbox-clear"
              >
                <Mochi state="idle" size={200} />
                <span className="t-t3">Nothing needs you</span>
              </div>
            )}
          {questions.length > 0 && (
            <div className="col" style={{ gap: 10, padding: "0 0 16px" }} data-testid="inbox-questions">
              <div className="t-t3" style={{ padding: "8px 4px 0" }}>
                Needs you
              </div>
              {questions.map((x) => (
                <div key={x.id} className="col" style={{ gap: 6 }}>
                  <div className="qwho" style={{ justifyContent: "space-between" }}>
                    <span>{[x.projectName, x.threadTitle || "Coordinator"].filter(Boolean).join(" · ")}</span>
                    <span>{age(x.createdMs, now)}</span>
                  </div>
                  <QuestionPanel q={x} from="inbox" />
                </div>
              ))}
            </div>
          )}
          {prod.length > 0 && <InboxGroup title="Production">{prod.map(row)}</InboxGroup>}
          {staging.length > 0 && <InboxGroup title="Staging">{staging.map(row)}</InboxGroup>}
          {inbox.logins.length > 0 && <InboxGroup title="Sign In">{inbox.logins.map(loginRow)}</InboxGroup>}
          {messages.length > 0 && <InboxGroup title="Messages">{messages.map(row)}</InboxGroup>}
          {dev.length > 0 && (
            <InboxGroup
              title="Dev"
              onApproveAll={() => {
                approveWithUndo(
                  dev.map((a) => a.id),
                  send,
                  `Approved ${dev.length}`,
                );
              }}
            >
              {dev.map(row)}
            </InboxGroup>
          )}
        </div>
        {showDetail && sel && (
          <div className="mdet" data-testid="approval-detail">
            {sel.action === "peer_message" ? (
              <MessageDetail key={sel.id} a={sel} held={held.has(sel.id)} onDone={() => next(sel.id)} />
            ) : (
              <Detail key={sel.id} a={sel} held={held.has(sel.id)} send={send} onDone={() => next(sel.id)} />
            )}
          </div>
        )}
      </div>
    </>
  );
}
