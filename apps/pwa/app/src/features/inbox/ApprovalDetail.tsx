import type { ApprovalVm } from "@app/client";
import { useEffect, useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { age } from "../../lib/format.ts";
import { harnessName } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { approveWithUndo, type Resolve } from "./held.ts";
import { ItemHead } from "./ItemHead.tsx";
import { RuleSheet } from "./RuleSheet.tsx";
import { actionText, amountOf, consequence, factLines, monoActions } from "./words.ts";

export function Detail({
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
  const [rule, setRule] = useState(false);
  const [err, setErr] = useState("");
  useEffect(() => setErr(""), [a.id]);
  const decided = a.status !== "pending" || held;
  const amount = amountOf(a);
  const node = a.action === "capability" && a.nodeName !== "";
  const label =
    a.action === "schedule"
      ? "New schedule"
      : node
        ? a.nodeName
        : a.action === "pair"
          ? "New machine"
          : harnessName[a.harness] || "Agent";
  const from = a.action === "schedule" ? harnessName[a.harness] || "Coordinator" : a.threadTitle;
  const command = actionText(a);
  const mono = monoActions.has(a.action);
  const title = amount ?? (mono ? consequence(a) || command : command);
  const what = node
    ? a.write
      ? "Write"
      : "Read"
    : amount
      ? consequence(a) || a.detail
      : mono
        ? ""
        : consequence(a);
  const deny = async () => {
    try {
      await c.request("approvalResolve", { id: a.id, decision: "deny", scope: "once" });
      toast("Denied");
      onDone();
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  const approve = () => {
    setErr("");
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
  const quiet =
    a.question ||
    a.action === "schedule" ||
    a.action === "pair" ||
    a.action === "secret" ||
    a.action === "push_branch" ||
    (node && a.write) ? (
      <button type="button" className="iquiet" onClick={askWhy} data-testid="ask-why">
        Ask Why
      </button>
    ) : (
      <button type="button" className="iquiet" onClick={() => setRule(true)} data-testid="always-allow">
        {a.action === "network" ? "Allow This Host" : "Always Allow"}
      </button>
    );
  return (
    <div className="iitem">
      <ItemHead
        project={a.project}
        projectName={a.projectName || label}
        from={from}
        age={age(a.createdMs, now)}
        title={title}
        amount={!!amount}
      />
      {what && <p className="iwhat">{what}</p>}
      {!amount && title !== command && (
        <div className="icode mono" data-testid="command">
          {command}
        </div>
      )}
      {facts.length > 0 && (
        <div className="icode mono" data-testid="facts">
          {facts.map((f) => (
            <div key={f.k + f.v}>
              {f.k.padEnd(Math.max(10, ...facts.map((x) => x.k.length + 2)), " ")}
              <b>{f.v}</b>
            </div>
          ))}
        </div>
      )}
      <Grp>
        {a.thread && (
          <MCell
            label="Thread"
            right={
              <button
                type="button"
                className="v"
                style={{ color: "var(--l1)" }}
                onClick={() => navigate(`/t/${a.thread}`)}
                data-testid="approval-thread"
              >
                {a.threadTitle}
              </button>
            }
          />
        )}
        <MCell label={a.action === "schedule" ? "Kind" : node ? "Node" : "Agent"} value={label} />
        {a.thread && a.machine && <MCell label="Machine" value={machineName} />}
      </Grp>
      {err && (
        <p className="err" style={{ textAlign: "center", marginTop: 14 }} data-testid="approve-error">
          {err}
        </p>
      )}
      {a.status === "pending" && !held ? (
        <div className="ibtns-w">
          <div className="ibtns">
            <button type="button" className="mbtn dest" onClick={deny} data-testid="deny">
              Deny
            </button>
            <button type="button" className="mbtn pri" onClick={approve} data-testid="approve">
              Approve
            </button>
          </div>
          {quiet}
        </div>
      ) : (
        decided && (
          <p className="idone" data-testid="decided">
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
