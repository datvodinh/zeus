import type { ApprovalVm } from "@app/client";
import { ActionHero } from "@app/ui";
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
import { RuleSheet } from "./RuleSheet.tsx";
import { actionText, amountOf, consequence, factLines } from "./words.ts";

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
                  style={{ color: "var(--l1)" }}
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
          {a.question ||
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
              {a.action === "network" ? "Allow This Host" : "Always Allow"}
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
          <button
            type="button"
            className="mbtn pri lg"
            style={{ width: 160 }}
            onClick={approve}
            data-testid="approve"
          >
            Approve
          </button>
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
