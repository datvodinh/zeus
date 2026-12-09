import type { ApprovalVm } from "@app/client";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { age } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { ItemHead } from "./ItemHead.tsx";
import { actionText } from "./words.ts";

/** A message from another thread: the full text, then plain Allow, Allow This Conversation or Deny. */
export function MessageDetail({ a, held, onDone }: { a: ApprovalVm; held: boolean; onDone: () => void }) {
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
  return (
    <div className="iitem">
      <ItemHead
        project={a.project}
        projectName={a.projectName || "Message"}
        from={`from ${a.fromTitle}`}
        age={age(a.createdMs, now)}
        title={actionText(a)}
      />
      <div className="icode icode-msg" data-testid="message-text">
        {a.detail}
      </div>
      <Grp>
        <MCell
          label="From"
          right={
            <button
              type="button"
              className="v"
              style={{ color: "var(--l1)" }}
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
              style={{ color: "var(--l1)" }}
              onClick={() => navigate(`/t/${a.thread}`)}
            >
              {a.threadTitle}
            </button>
          }
        />
      </Grp>
      {err && (
        <p className="err" style={{ textAlign: "center", marginTop: 14 }} data-testid="approve-error">
          {err}
        </p>
      )}
      {a.status === "pending" && !held ? (
        <div className="ibtns-w">
          <div className="ibtns">
            <button type="button" className="mbtn dest" onClick={decide("deny", "once")} data-testid="deny">
              Deny
            </button>
            <button
              type="button"
              className="mbtn pri"
              onClick={decide("allow", "once")}
              data-testid="approve"
            >
              Allow
            </button>
          </div>
          <button
            type="button"
            className="iquiet"
            onClick={decide("allow", "conversation")}
            data-testid="allow-conversation"
          >
            Allow This Conversation
          </button>
        </div>
      ) : (
        <p className="idone" data-testid="decided">
          {a.status === "allowed" ? "Allowed" : a.status === "denied" ? "Denied" : "Expired"}
        </p>
      )}
    </div>
  );
}
