// Inbox: the only place approvals happen. Groups Production, Sign In, Messages and Dev; the detail has the exact action,
// Hold to Approve with the passkey for production, Approve for dev, Deny, Ask Why, Always Allow with a rule.
import type { ApprovalVm, LoginVm } from "@app/client";
import { stepUp } from "@app/client";
import { ActionHero, HoldButton, InboxGroup, InboxRow, Sheet } from "@app/ui";
import { useEffect, useState, useSyncExternalStore } from "react";
import { Back, Grp, MCell, Mochi, Popup, SearchField, SheetFoot, Tbar } from "../kit.tsx";
import {
  age,
  envLong,
  envWord,
  harnessName,
  navigate,
  toast,
  useClient,
  useLoad,
  useNow,
  useView,
  useWide,
} from "../lib.tsx";
import { QuestionPanel } from "../question.tsx";

// ---------- approve with Undo: the decision is sent after a short grace period ----------

const UNDO_MS = 4000;
const held = new Map<string, ReturnType<typeof setTimeout>>();
const heldListeners = new Set<() => void>();
let heldVersion = 0;
const bump = () => {
  heldVersion++;
  for (const f of heldListeners) f();
};
function useHeld() {
  useSyncExternalStore(
    (f) => (heldListeners.add(f), () => heldListeners.delete(f)),
    () => heldVersion,
  );
  return held;
}

type Resolve = (id: string) => Promise<unknown>;

function approveWithUndo(ids: string[], send: Resolve, label = "Approved") {
  for (const id of ids) {
    held.set(
      id,
      setTimeout(() => {
        held.delete(id);
        bump();
        void send(id).catch((e: Error) => toast(e.message));
      }, UNDO_MS),
    );
  }
  bump();
  toast(label, "Undo", () => {
    for (const id of ids) {
      clearTimeout(held.get(id));
      held.delete(id);
    }
    bump();
  });
}

// ---------- words ----------

const monoActions = new Set([
  "shell",
  "secret",
  "push",
  "push_branch",
  "file_write",
  "file_read",
  "network",
  "capability",
  "schedule",
  "cu_action",
]);

function actionText(a: ApprovalVm): string {
  if (a.action === "pair") return `Add ${a.detail || a.machine}`;
  if (a.action === "peer_message") return a.why || (a.detail.split("\n")[0] ?? "");
  return a.detail || a.action;
}

function consequence(a: ApprovalVm): string {
  if (a.action === "peer_message") return `To ${a.threadTitle}`;
  if (a.action === "schedule") return a.why;
  if (a.action === "capability" && a.nodeName) return `${a.nodeName} · ${a.write ? "Write" : "Read"}`;
  if (a.why) return a.why;
  return (
    {
      push: "Publishes outside the machine",
      file_write: "Writes a file",
      file_read: "Reads outside the project",
      network: "Reaches the network",
      capability: "Uses a capability",
      cu_action: "Acts on the screen",
      pair: "Joins your machines",
      secret: "Hands a credential to the agent",
    }[a.action] ?? ""
  );
}

function amountOf(a: ApprovalVm): string | undefined {
  return /\$[\d,]+(\.\d+)?/.exec(a.detail)?.[0];
}

function threadWord(a: ApprovalVm) {
  if (a.action === "peer_message") return `from ${a.fromTitle}`;
  return a.action === "schedule" ? "New schedule" : a.threadTitle;
}

/** A rule pattern for a command: the words before its flags and paths, then *. */
export function rulePattern(cmd: string): string {
  const words = cmd.trim().split(/\s+/);
  const keep: string[] = [];
  for (const w of words) {
    if (w.startsWith("-") || w.includes("/") || w.includes("=") || /^\d/.test(w)) break;
    keep.push(w);
    if (keep.length === 3) break;
  }
  return `${(keep.length ? keep : words.slice(0, 1)).join(" ")}*`;
}

// ---------- screen ----------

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

/** The code a sign-in page showed, pasted back into that sign-in. */
function PasteCode({ id }: { id: string }) {
  const c = useClient();
  const [code, setCode] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const submit = async () => {
    setBusy(true);
    setErr("");
    try {
      await c.request("loginCode", { id, code: code.trim() });
      setCode("");
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };
  return (
    <form
      style={{ display: "flex", gap: 8, padding: "0 16px 12px" }}
      onSubmit={(e) => {
        e.preventDefault();
        void submit();
      }}
    >
      <input
        className="field-in mono"
        aria-label="Code"
        value={code}
        onChange={(e) => setCode(e.target.value)}
        placeholder="Paste the code"
        autoComplete="off"
        data-testid="login-code"
        style={{ flex: 1 }}
      />
      <button type="submit" className="mbtn pri" disabled={busy || !code.trim()} data-testid="login-connect">
        Connect
      </button>
      {err && <p className="err">{err}</p>}
    </form>
  );
}

function loginName(h: string) {
  return (
    {
      codex: "ChatGPT",
      opencode: "ChatGPT in OpenCode",
      "claude-code": "Claude",
      "gemini-cli": "Google",
      "grok-build": "Grok",
    }[h] ??
    harnessName[h] ??
    h
  );
}

function factLines(facts: string[]) {
  return facts.map((f) => {
    const i = f.indexOf(" ");
    return i < 0 ? { k: f, v: "" } : { k: f.slice(0, i), v: f.slice(i + 1) };
  });
}

function Detail({
  a,
  held,
  send,
  onDone,
}: {
  a: ApprovalVm;
  held: boolean;
  send: Resolve;
  onDone: () => void;
}) {
  const c = useClient();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const now = useNow(30000);
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const [rule, setRule] = useState(false);
  const [err, setErr] = useState("");
  useEffect(() => setErr(""), [a.id]);
  const decided = a.status !== "pending" || held;
  const prod = a.env === "prod";
  const amount = amountOf(a);
  const node = a.action === "capability" && a.nodeName !== "";
  const label = `${envLong[a.env] ?? a.env}${a.action === "schedule" ? " · New schedule" : node ? ` · ${a.nodeName}` : ""}`;
  const meta = [
    a.projectName,
    a.action === "schedule" ? harnessName[a.harness] || "Coordinator" : a.threadTitle,
    age(a.createdMs, now),
  ]
    .filter(Boolean)
    .join(" · ");
  const deny = async () => {
    try {
      await c.request("approvalResolve", { id: a.id, decision: "deny", scope: "once" });
      toast("Denied");
      onDone();
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  const approve = async () => {
    setErr("");
    if (prod && (settings.data?.approveProdWith !== "hold" || (node && a.write))) {
      try {
        await stepUp();
      } catch (e) {
        setErr((e as Error).message);
        return;
      }
    }
    approveWithUndo([a.id], send);
    onDone();
  };
  const askWhy = async () => {
    const text = `Why do you need this: ${actionText(a)}?`;
    try {
      if (a.thread) {
        await c.request("threadSend", { thread: a.thread, text });
        navigate(`/t/${a.thread}`);
      } else if (a.project) {
        await c.request("chatSend", { project: a.project, text });
        navigate(`/p/${a.project}`);
      }
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  const facts = factLines(a.facts);
  const machineName = fleet.machines.find((m) => m.id === a.machine)?.name ?? a.machine;
  return (
    <div className="col" style={{ paddingBottom: 40 }}>
      <ActionHero
        label={label}
        amount={amount}
        command={amount ? undefined : actionText(a)}
        what={node ? (a.write ? "Write" : "Read") : amount ? consequence(a) || a.detail : consequence(a)}
        meta={meta}
      />
      {facts.length > 0 && (
        <div className="icode" data-testid="facts">
          {facts.map((f) => (
            <div key={f.k + f.v}>
              {f.k.padEnd(Math.max(10, ...facts.map((x) => x.k.length + 2)), " ")}
              <b>{f.v}</b>
            </div>
          ))}
        </div>
      )}
      <div className="icode-w">
        {a.thread && (
          <Grp>
            <MCell
              label="Thread"
              right={
                <button
                  type="button"
                  className="v"
                  style={{ color: "#fff" }}
                  onClick={() => navigate(`/t/${a.thread}`)}
                >
                  {a.threadTitle}
                </button>
              }
            />
            {a.machine && <MCell label="Machine" value={machineName} />}
          </Grp>
        )}
      </div>
      {err && (
        <p className="err" style={{ textAlign: "center", marginTop: 14 }} data-testid="approve-error">
          {err}
        </p>
      )}
      {a.status === "pending" && !held ? (
        <div className="abtns">
          {prod ||
          a.question ||
          a.action === "schedule" ||
          a.action === "pair" ||
          a.action === "secret" ||
          a.action === "push_branch" ||
          (node && a.write) ? (
            <button type="button" className="mbtn lg" onClick={askWhy} data-testid="ask-why">
              Ask Why
            </button>
          ) : (
            <button
              type="button"
              className="mbtn lg"
              onClick={() => setRule(true)}
              data-testid="always-allow"
            >
              {a.action === "network" ? "Allow This Host" : "Always Allow"} on {envWord[a.env] ?? "Dev"}
            </button>
          )}
          <span className="sp" />
          <button
            type="button"
            className="mbtn lg dest"
            style={{ width: 110 }}
            onClick={deny}
            data-testid="deny"
          >
            Deny
          </button>
          {prod ? (
            <HoldButton onConfirm={approve} />
          ) : (
            <button
              type="button"
              className="mbtn pri lg"
              style={{ width: 160 }}
              onClick={approve}
              data-testid="approve"
            >
              Approve
            </button>
          )}
        </div>
      ) : (
        decided && (
          <p className="l2" style={{ textAlign: "center", marginTop: 22 }} data-testid="decided">
            {held
              ? "Approved"
              : a.status === "allowed"
                ? `Approved${a.decidedBy ? ` by ${a.decidedBy}` : ""}`
                : a.status === "denied"
                  ? "Denied"
                  : "Expired"}
          </p>
        )
      )}
      {rule && (
        <RuleSheet
          a={a}
          onClose={() => setRule(false)}
          onSaved={() => {
            setRule(false);
            toast("Approved");
            onDone();
          }}
        />
      )}
    </div>
  );
}

/** A message from another thread: the full text, then plain Allow, Allow This Conversation or Deny. */
function MessageDetail({ a, held, onDone }: { a: ApprovalVm; held: boolean; onDone: () => void }) {
  const c = useClient();
  const now = useNow(30000);
  const [err, setErr] = useState("");
  const decide = (decision: "allow" | "deny", scope: "once" | "conversation") => async () => {
    try {
      await c.request("approvalResolve", { id: a.id, decision, scope });
      toast(decision === "deny" ? "Denied" : "Allowed");
      onDone();
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  const meta = [a.projectName, `from ${a.fromTitle}`, age(a.createdMs, now)].filter(Boolean).join(" · ");
  return (
    <div className="col" style={{ paddingBottom: 40 }}>
      <ActionHero label="Message" command={actionText(a)} what={consequence(a)} meta={meta} />
      <div className="icode" data-testid="message-text" style={{ whiteSpace: "pre-wrap" }}>
        {a.detail}
      </div>
      <div className="icode-w">
        <Grp>
          <MCell
            label="From"
            right={
              <button
                type="button"
                className="v"
                style={{ color: "#fff" }}
                onClick={() => navigate(`/t/${a.fromThread}`)}
              >
                {a.fromTitle}
              </button>
            }
          />
          <MCell
            label="To"
            right={
              <button
                type="button"
                className="v"
                style={{ color: "#fff" }}
                onClick={() => navigate(`/t/${a.thread}`)}
              >
                {a.threadTitle}
              </button>
            }
          />
        </Grp>
      </div>
      {err && (
        <p className="err" style={{ textAlign: "center", marginTop: 14 }} data-testid="approve-error">
          {err}
        </p>
      )}
      {a.status === "pending" && !held ? (
        <div className="abtns">
          <button
            type="button"
            className="mbtn lg"
            onClick={decide("allow", "conversation")}
            data-testid="allow-conversation"
          >
            Allow This Conversation
          </button>
          <span className="sp" />
          <button
            type="button"
            className="mbtn lg dest"
            style={{ width: 110 }}
            onClick={decide("deny", "once")}
            data-testid="deny"
          >
            Deny
          </button>
          <button
            type="button"
            className="mbtn pri lg"
            style={{ width: 160 }}
            onClick={decide("allow", "once")}
            data-testid="approve"
          >
            Allow
          </button>
        </div>
      ) : (
        <p className="l2" style={{ textAlign: "center", marginTop: 22 }} data-testid="decided">
          {a.status === "allowed" ? "Allowed" : a.status === "denied" ? "Denied" : "Expired"}
        </p>
      )}
    </div>
  );
}

const expiries = [
  { value: "7", label: "In 7 days" },
  { value: "30", label: "In 30 days" },
  { value: "90", label: "In 90 days" },
  { value: "0", label: "Never" },
];

function RuleSheet({ a, onClose, onSaved }: { a: ApprovalVm; onClose: () => void; onSaved: () => void }) {
  const c = useClient();
  const [pattern, setPattern] = useState(
    a.action === "shell" || a.action === "push" ? rulePattern(a.detail) : `${a.detail}`,
  );
  const [harness, setHarness] = useState(a.harness);
  const [env, setEnv] = useState(a.env === "staging" ? "staging" : "dev");
  const [days, setDays] = useState("30");
  const [err, setErr] = useState("");
  return (
    <Sheet title="New Rule" onClose={onClose}>
      <input
        className="field-in mono"
        style={{ height: 40, fontSize: 13, color: "#fff" }}
        aria-label="Pattern"
        value={pattern}
        onChange={(e) => setPattern(e.target.value)}
        data-testid="rule-pattern"
      />
      <Grp>
        <MCell
          label="Agent"
          right={
            <Popup
              label="Agent"
              value={harness}
              onChange={setHarness}
              options={[...new Set([a.harness, "claude-code", "codex", "opencode", "computer-use"])]
                .filter(Boolean)
                .map((h) => ({ value: h, label: harnessName[h] ?? h }))}
            />
          }
        />
        <MCell
          label="Environment"
          right={
            <Popup
              label="Environment"
              value={env}
              onChange={setEnv}
              options={[
                { value: "dev", label: "Dev" },
                { value: "staging", label: "Staging" },
              ]}
            />
          }
        />
        <MCell
          label="Expires"
          right={
            <Popup label="Expires" value={days} onChange={setDays} options={expiries} testId="rule-expires" />
          }
        />
      </Grp>
      {err && <p className="err">{err}</p>}
      <SheetFoot
        onBack={onClose}
        primary="Save and Approve"
        disabled={!pattern.trim()}
        onPrimary={async () => {
          try {
            await c.request("approvalResolve", {
              id: a.id,
              decision: "allow",
              scope: "always",
              rule: {
                id: "",
                pattern: pattern.trim(),
                action: a.action,
                harness,
                env,
                project: a.project,
                expiresMs: days === "0" ? 0n : BigInt(Date.now() + Number(days) * 86400000),
                createdBy: "",
                createdMs: 0n,
              },
            });
            onSaved();
          } catch (e) {
            setErr((e as Error).message);
          }
        }}
      />
    </Sheet>
  );
}
