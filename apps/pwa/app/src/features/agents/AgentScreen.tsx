import { Row, Rows, useDesk } from "@app/ui";
import { AgentMark } from "../../components/agents/AgentMark.tsx";
import { Gone } from "../../components/chrome/Gone.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { Meter } from "../../components/form/Meter.tsx";
import { ModelPopup } from "../../components/form/ModelPopup.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { count, mark, midway } from "../../lib/format.ts";
import { AgentMachines } from "./AgentMachines.tsx";
import { type AgentVm, type Limit, spendCaps } from "./agents.ts";
import { type Agents, useAgents } from "./useAgents.ts";

const HOME = "/machines/agents";

export function AgentScreen({ id }: { id: string }) {
  const wide = useDesk();
  const all = useAgents();
  const a = all.list.find((x) => x.harness === id || x.record.id === id);
  if (!a) return all.loaded ? <Gone what="Agent" home={HOME} /> : <Page title="" back={HOME} />;
  const signed = a.on.filter((m) => m.sign?.state === "yes").length;
  return (
    <Page
      title={a.name}
      sub={signed > 0 ? `Signed in on ${count(signed, "machine")}` : a.line}
      back={wide ? undefined : HOME}
      testId="agent-detail"
    >
      {!wide && (
        <div className="bigmark">
          <AgentMark harness={a.harness} />
        </div>
      )}
      {all.loaded && <Body a={a} all={all} />}
    </Page>
  );
}

function Body({ a, all }: { a: AgentVm; all: Agents }) {
  if (a.on.length + a.off.length === 0)
    return (
      <p className="t-sub t2 center-text" data-testid="agent-nowhere">
        Install {a.name} on a machine and it shows here within a minute.
      </p>
    );
  return (
    <>
      {a.on.length > 0 && !a.out && (
        <>
          <Meters a={a} all={all} />
          <Rows>
            <Row
              label="Model"
              right={
                <ModelPopup
                  harness={a.harness}
                  value={a.record.model}
                  onChange={(model) => all.save(a, { model })}
                  testId="agent-model"
                />
              }
            />
          </Rows>
        </>
      )}
      <AgentMachines a={a} all={all} />
    </>
  );
}

function Meters({ a, all }: { a: AgentVm; all: Agents }) {
  const { session, week, key } = a.limits;
  const meters: [string, Limit | undefined][] = [
    ["This session", session],
    ["This week", week],
  ];
  if (!session && !week && !key) return null;
  return (
    <div className="rows" data-testid="usage">
      {meters.map(
        ([label, of]) => of && <Meter key={label} label={label} value={usedWords(of)} pct={of.used * 100} />,
      )}
      {key && (
        <>
          <Meter
            label="API key today"
            value={`$${key.spent.toFixed(2)}`}
            pct={all.spendCap ? (key.spent / all.spendCap) * 100 : 0}
          />
          <Row
            label="Most a day"
            right={
              <Popup
                label="Most a day"
                value={String(all.spendCap)}
                options={spendCaps(all.spendCap)}
                onChange={(usd) => all.setSpendCap(Number(usd))}
                testId="key-spend"
              />
            }
          />
        </>
      )}
    </div>
  );
}

function usedWords(of: Limit): string {
  const pct = `${Math.round(of.used * 100)}%`;
  return of.resetsMs ? `${pct}, resets ${midway(mark(of.resetsMs))}` : pct;
}
