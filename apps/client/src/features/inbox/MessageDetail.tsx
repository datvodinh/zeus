import type { ApprovalVm } from "@app/client";
import { ActionHero } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { age } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { held } from "./held.ts";
import { actionText, consequence } from "./words.ts";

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
