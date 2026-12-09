import type { Settings } from "@app/protocol";
import { Toggle } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { harnessName } from "../../lib/names.ts";
import type { Save } from "./General.tsx";
import { agentModes, quiet, quietLabel } from "./options.ts";

export function Approvals({ s, save }: { s: Settings; save: Save }) {
  const c = useClient();
  const rules = useLoad((c) => c.call("ruleList", {}, "rules"), []);
  const now = useNow(60000);
  const [open, setOpen] = useState("");
  return (
    <>
      <Grp head="How you approve">
        <MCell
          label="Approvals on iPhone"
          right={
            <Toggle
              on={s.approvalsOnPhone}
              label="Approvals on iPhone"
              onChange={(v) => void save({ approvalsOnPhone: v })}
            />
          }
        />
        <MCell
          label="Quiet hours"
          right={
            <Popup
              label="Quiet hours"
              value={s.quietHours}
              onChange={(v) => void save({ quietHours: v })}
              options={[...new Set([s.quietHours, ...quiet])].map((q) => ({
                value: q,
                label: quietLabel(q),
              }))}
            />
          }
        />
      </Grp>
      <Grp head="Agents" testId="agents-ask">
        <MCell
          label="Agents"
          right={
            <Popup
              label="Agents"
              value={s.agentMode || "auto"}
              onChange={(v) => void save({ agentMode: v })}
              options={agentModes}
              testId="agent-mode"
            />
          }
        />
        <MCell
          label="Messages from threads"
          right={
            <Popup
              label="Messages from threads"
              value={s.inbound || "accept"}
              onChange={(v) => void save({ inbound: v })}
              options={[
                { value: "accept", label: "Accept" },
                { value: "ask", label: "Ask" },
                { value: "refuse", label: "Refuse" },
              ]}
              testId="workspace-inbound"
            />
          }
        />
      </Grp>
      {(rules.data?.rules.length ?? 0) > 0 && (
        <Grp head="Standing rules" testId="rules">
          {rules.data?.rules.map((r) => (
            <MCell
              key={r.id}
              onClick={() => setOpen(open === r.id ? "" : r.id)}
              label={
                <>
                  <span className="mono">{r.pattern}</span>
                  {r.harness && ` · ${harnessName[r.harness] ?? r.harness}`}
                </>
              }
              right={
                open === r.id ? (
                  <span
                    role="button"
                    tabIndex={0}
                    className="mbtn dest"
                    style={{ marginLeft: "auto" }}
                    onClick={(e) => {
                      e.stopPropagation();
                      void c.request("ruleDelete", { id: r.id }).then(rules.reload);
                    }}
                    onKeyDown={() => {}}
                    data-testid="delete-rule"
                  >
                    Delete Rule
                  </span>
                ) : (
                  <span className="v">
                    {Number(r.expiresMs)
                      ? `${Math.max(0, Math.ceil((Number(r.expiresMs) - now) / 86400000))} days left`
                      : "No end"}
                  </span>
                )
              }
              testId="rule"
            />
          ))}
        </Grp>
      )}
    </>
  );
}
