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
import { envModes, hourLabel, hours, quiet, quietLabel, topicLabel, topicSets } from "./options.ts";

export function Approvals({ s, save }: { s: Settings; save: Save }) {
  const c = useClient();
  const rules = useLoad((c) => c.call("ruleList", {}, "rules"), []);
  const now = useNow(60000);
  const [open, setOpen] = useState("");
  const topics = s.briefTopics.join(",");
  return (
    <>
      <Grp head="Coordinator">
        <MCell
          label="Daily brief"
          right={
            <Popup
              label="Daily brief"
              value={s.briefTime}
              onChange={(v) => void save({ briefTime: v })}
              options={[
                { value: "", label: "Off" },
                ...hours.map((h) => ({ value: h, label: hourLabel(h) })),
              ]}
              testId="brief-time"
            />
          }
        />
        <MCell
          label="Brief topics"
          right={
            <Popup
              label="Brief topics"
              value={topics}
              onChange={(v) => void save({ briefTopics: topicSets[v] ?? [] })}
              options={[...new Set([topics, ...Object.keys(topicSets)])].map((k) => ({
                value: k,
                label: topicLabel(k),
              }))}
            />
          }
        />
      </Grp>
      <Grp head="How you approve">
        <MCell
          label="Approve production with"
          right={
            <Popup
              label="Approve production with"
              value={s.approveProdWith}
              onChange={(v) => void save({ approveProdWith: v })}
              options={[
                { value: "hold_passkey", label: "Hold + Touch ID" },
                { value: "hold", label: "Hold" },
              ]}
              testId="approve-prod-with"
            />
          }
        />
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
      <Grp head="Defaults by environment">
        {(["dev", "staging", "prod"] as const).map((e) => (
          <MCell
            key={e}
            label={{ dev: "Dev", staging: "Staging", prod: "Prod" }[e]}
            right={
              <Popup
                label={e}
                value={s.envDefaults[e] ?? "auto"}
                onChange={(v) => void save({ envDefaults: { ...s.envDefaults, [e]: v } })}
                options={envModes}
              />
            }
          />
        ))}
      </Grp>
      <Grp head="Messages from threads" testId="env-inbound">
        {(["dev", "staging", "prod"] as const).map((e) => (
          <MCell
            key={e}
            label={{ dev: "Dev", staging: "Staging", prod: "Prod" }[e]}
            right={
              <Popup
                label={`Messages from threads in ${e}`}
                value={s.envInbound?.[e] || "accept"}
                onChange={(v) => void save({ envInbound: { ...s.envInbound, [e]: v } })}
                options={[
                  { value: "accept", label: "Accept" },
                  { value: "ask", label: "Ask" },
                  { value: "refuse", label: "Refuse" },
                ]}
                testId={`inbound-${e}`}
              />
            }
          />
        ))}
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
                  {r.env && ` · ${{ dev: "Dev", staging: "Staging", prod: "Prod" }[r.env] ?? r.env}`}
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
