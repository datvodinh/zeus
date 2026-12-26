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
import { agentModes, inbound } from "./options.ts";

const DAY = 86_400_000;

function endWords(rule: RuleInfo, now: number): string {
  const agent = rule.harness && (harnessName[rule.harness] ?? rule.harness);
  const days = Math.max(0, Math.ceil((Number(rule.expiresMs) - now) / DAY));
  const end = Number(rule.expiresMs) ? `${count(days, "day")} left` : "No end";
  return agent ? `${agent}, ${end}` : end;
}

function Allowed() {
  const c = useClient();
  const now = useNow(60_000);
  const out = useLater();
  const { data, reload } = useLoad((x) => x.call("ruleList", {}, "rules"), []);
  if (!data) return null;
  const rules = data.rules.filter((r) => !out.has(`rule:${r.id}`));
  const remove = (id: string) =>
    later(`rule:${id}`, "Deleted", () => c.request("ruleDelete", { id }).then(reload));
  return (
    <Rows head="Always allowed" testId="rules">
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
      {!rules.length && <Row label={<span className="t2">Nothing yet</span>} />}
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
          label="Answer on iPhone"
          right={
            <Toggle
              on={s.approvalsOnPhone}
              label="Answer on iPhone"
              onChange={(v) => save({ approvalsOnPhone: v })}
              testId="answer-on-phone"
            />
          }
        />
        <Row
          label="Messages from threads"
          right={
            <Popup
              label="Messages from threads"
              value={s.inbound || "accept"}
              onChange={(v) => save({ inbound: v })}
              options={inbound}
              testId="workspace-inbound"
            />
          }
        />
      </Rows>
      <Allowed />
    </>
  );
}
