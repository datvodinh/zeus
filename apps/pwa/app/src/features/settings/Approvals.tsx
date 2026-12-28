import type { RuleInfo } from "@app/protocol";
import { Icon, Row, Rows, Toggle } from "@app/ui";
import { PickRow } from "../../components/form/PickRow.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { useSettings } from "../../hooks/useSettings.ts";
import { count } from "../../lib/format.ts";
import { later, useLater } from "../../lib/later.ts";
import { harnessName } from "../../lib/names.ts";
import { inbound } from "../../lib/settings/inbound.ts";
import { Network } from "./Network.tsx";
import { agentModes } from "./options.ts";

const DAY = 86_400_000;

function endWords(rule: RuleInfo, now: number): string {
  const agent = rule.harness && (harnessName[rule.harness] ?? rule.harness);
  const days = Math.max(0, Math.ceil((Number(rule.expiresMs) - now) / DAY));
  return [agent, Number(rule.expiresMs) > 0 && `${count(days, "day")} left`].filter(Boolean).join(", ");
}

function Allowed() {
  const c = useClient();
  const now = useNow(60_000);
  const out = useLater();
  const { data, reload } = useLoad((x) => x.call("ruleList", {}, "rules"), []);
  const rules = (data?.rules ?? []).filter((r) => !out.has(`rule:${r.id}`));
  if (rules.length === 0) return null;
  const remove = (id: string) =>
    later(`rule:${id}`, "Deleted", () => c.request("ruleDelete", { id }).then(reload));
  return (
    <Rows head="Allowed without asking" testId="rules">
      {rules.map((r) => (
        <div key={r.id} className="k-word" data-testid="rule">
          <span className="grow one mono">{r.pattern}</span>
          <span className="t-sub t2 one">{endWords(r, now)}</span>
          <button
            type="button"
            className="ib press"
            aria-label={`Delete ${r.pattern}`}
            onClick={() => remove(r.id)}
            data-testid="delete-rule"
          >
            <Icon name="x" size={14} />
          </button>
        </div>
      ))}
    </Rows>
  );
}

export function Approvals() {
  const { s, save } = useSettings();
  if (!s) return null;
  const mode = s.agentMode || "auto";
  return (
    <>
      <section className="rowset" data-testid="agents-ask">
        <h2 className="sec">Agents</h2>
        <div className="rows" role="radiogroup" aria-label="Agents" data-mode={mode} data-testid="agent-mode">
          {agentModes.map((m) => (
            <PickRow
              key={m.value}
              label={m.label}
              on={m.value === mode}
              onPick={() => save({ agentMode: m.value })}
              testId={`mode-${m.value}`}
            />
          ))}
        </div>
      </section>
      <Rows>
        <Row
          label="Approve from iPhone"
          right={
            <Toggle
              on={s.approvalsOnPhone}
              label="Approve from iPhone"
              onChange={(v) => save({ approvalsOnPhone: v })}
              testId="answer-on-phone"
            />
          }
        />
        <Row
          label="Threads can message"
          right={
            <Popup
              label="Threads can message"
              value={s.inbound || "accept"}
              onChange={(v) => save({ inbound: v })}
              options={inbound}
              testId="workspace-inbound"
            />
          }
        />
      </Rows>
      <Allowed />
      <Network />
    </>
  );
}
