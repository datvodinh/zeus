import { Row, Rows, Toggle } from "@app/ui";
import { type ReactNode, useState } from "react";
import { AgentMark } from "../../components/agents/AgentMark.tsx";
import { Gone } from "../../components/chrome/Gone.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { Meter } from "../../components/form/Meter.tsx";
import { ModelPopup } from "../../components/form/ModelPopup.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { MachinesSheet, machineWords } from "../../components/machines/MachinesSheet.tsx";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { modelName } from "../../hooks/useModels.ts";
import { mark, midway } from "../../lib/format.ts";
import { hostHarnesses } from "../../lib/names.ts";
import { AllowOn } from "./AllowOn.tsx";
import { type AgentVm, hostOf, type Limit, runBy, shortName } from "./agents.ts";
import { HostsSheet } from "./HostsSheet.tsx";
import { SignedInOn } from "./SignedInOn.tsx";
import { type Agents, useAgents } from "./useAgents.ts";

const HOME = "/machines/agents";
const several = ["1", "2", "3", "4", "5"];

const freely = [
  ["autoTests", "Run tests"],
  ["autoEdits", "Edit files, open pull requests"],
  ["autoPackages", "Install packages"],
] as const;

export function AgentScreen({ id }: { id: string }) {
  const wide = useWideWindow();
  const all = useAgents();
  const a = all.list.find((x) => x.harness === id || x.record.id === id);
  if (!a) return all.loaded ? <Gone what="Agent" home={HOME} /> : <Page title="" back={HOME} />;
  const signed = a.on.filter((m) => m.sign?.state === "yes").length;
  return (
    <Page
      title={a.name}
      sub={signed > 0 ? `Signed in on ${signed === 1 ? "1 machine" : `${signed} machines`}` : a.line}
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
  const hosts = hostHarnesses.includes(a.harness) && (a.host >= 0 || (a.on.length > 0 && !a.out));
  if (a.on.length === 0)
    return (
      <>
        {hosts && <Projects a={a} all={all} />}
        {a.off.length > 0 ? (
          <AllowOn a={a} />
        ) : (
          <p className="t-sub t2 center-text" data-testid="agent-nowhere">
            Install {a.name} on a machine and it shows here within a minute.
          </p>
        )}
      </>
    );
  return (
    <>
      {hosts && <Projects a={a} all={all} />}
      {!a.out && (
        <>
          <Threads a={a} all={all} head={hosts ? "Threads" : undefined} />
          <Meters a={a} />
          <Rows head="Without asking">
            {freely.map(([key, label]) => (
              <Row
                key={key}
                label={label}
                right={
                  <Toggle on={a.record[key]} label={label} onChange={(on) => all.save(a, { [key]: on })} />
                }
              />
            ))}
          </Rows>
        </>
      )}
      <SignedInOn a={a} />
      <AllowOn a={a} />
    </>
  );
}

function Projects({ a, all }: { a: AgentVm; all: Agents }) {
  const [sheet, setSheet] = useState(false);
  const { hosts, setHosts } = all;
  const host = hosts[a.host];
  const next = hosts[a.host + 1];
  const spare = next && (next.harness === a.harness ? modelName(next.model) : shortName(next.harness));
  return (
    <div className="rows">
      <Row
        label="Runs your projects"
        right={
          <Toggle
            on={a.host === 0}
            label="Runs your projects"
            disabled={a.host === 0 && hosts.every((h) => h.harness === a.harness)}
            onChange={(on) => setHosts(runBy(hosts, a.harness, on))}
            testId="runs-projects"
          />
        }
      />
      {host && (
        <>
          <Row
            label="Model"
            right={
              <ModelPopup
                harness={a.harness}
                value={host.model}
                onChange={(model) =>
                  setHosts(hosts.map((h, i) => (i === a.host ? hostOf(h.harness, model) : h)))
                }
                testId="host-model"
              />
            }
          />
          <Row
            label="If it is busy"
            value={spare ?? "No one"}
            go
            onClick={() => setSheet(true)}
            testId="open-hosts"
          />
        </>
      )}
      {sheet && <HostsSheet hosts={hosts} setHosts={setHosts} onClose={() => setSheet(false)} />}
    </div>
  );
}

function Threads({ a, all, head }: { a: AgentVm; all: Agents; head?: ReactNode }) {
  const [sheet, setSheet] = useState(false);
  const chosen = a.record.machines;
  const at = String(a.record.maxParallel || 3);
  return (
    <Rows head={head}>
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
      <Row
        label={head ? "At once" : "Threads at once"}
        right={
          <Popup
            label="Threads at once"
            value={at}
            onChange={(v) => all.save(a, { maxParallel: Number(v) })}
            options={(several.includes(at) ? several : [...several, at]).map((n) => ({ value: n, label: n }))}
            testId="agent-parallel"
          />
        }
      />
      <Row
        label="Runs on"
        value={machineWords(chosen)}
        go
        onClick={() => setSheet(true)}
        testId="agent-machines"
      />
      {sheet && (
        <MachinesSheet
          title="Runs on"
          chosen={chosen}
          only={a.on.map((m) => m.name)}
          onChange={(machines) => all.save(a, { machines })}
          onClose={() => setSheet(false)}
        />
      )}
    </Rows>
  );
}

function Meters({ a }: { a: AgentVm }) {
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
        <Meter
          label="API key today"
          value={`$${key.spent.toFixed(2)} of $${key.cap.toFixed(0)}`}
          pct={key.cap ? (key.spent / key.cap) * 100 : 0}
        />
      )}
    </div>
  );
}

function usedWords(of: Limit): string {
  const pct = `${Math.round(of.used * 100)}%`;
  return of.resetsMs ? `${pct}, resets ${midway(mark(of.resetsMs))}` : pct;
}
