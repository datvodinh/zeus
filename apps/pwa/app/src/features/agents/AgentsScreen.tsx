import { cx, Row, useDesk } from "@app/ui";
import { AgentMark } from "../../components/agents/AgentMark.tsx";
import { AgentRow } from "../../components/agents/AgentRow.tsx";
import { useConnections } from "../../hooks/useConnections.ts";
import { modelName } from "../../hooks/useModels.ts";
import { navigate } from "../../lib/router.ts";
import { useOfferFirst } from "../../lib/window/inspector.ts";
import type { AgentVm, Limit } from "./agents.ts";
import { useAgents } from "./useAgents.ts";

const pathOf = (a: AgentVm) => `/machines/agents/${a.harness}`;

export function AgentsScreen({ on }: { on?: string }) {
  const wide = useDesk();
  const { list, loaded, hosts } = useAgents();
  const [first] = list;
  useOfferFirst("/machines/agents", loaded && first ? pathOf(first) : undefined);
  if (!loaded) return null;
  if (wide) return <Table list={list} on={on} modelOf={(a) => hosts[a.host]?.model ?? a.record.model} />;
  const row = (a: AgentVm) => (
    <AgentRow
      key={a.harness}
      harness={a.harness}
      name={a.name}
      line={a.line}
      signIn={a.out}
      onClick={() => navigate(pathOf(a))}
      testId="agent-row"
    />
  );
  return (
    <div className="col over-list" data-testid="agent-list">
      <div className="rows">{list.filter((a) => a.host >= 0).map(row)}</div>
      <div className="rows">{list.filter((a) => a.host < 0).map(row)}</div>
      <Connections />
    </div>
  );
}

function Connections() {
  const { list } = useConnections();
  return (
    <div className="rows">
      <Row
        label="Connections"
        value={<span className="num">{list.length}</span>}
        go
        onClick={() => navigate("/machines/connections")}
        testId="open-connections"
      />
    </div>
  );
}

function Table({ list, on, modelOf }: { list: AgentVm[]; on?: string; modelOf: (a: AgentVm) => string }) {
  return (
    <div className="table agents" data-testid="agent-list">
      <div className="thead">
        <span className="grow">Name</span>
        <span className="c1">This session</span>
        <span className="c1">This week</span>
        <span className="c2">Model</span>
      </div>
      <div className="tbody">
        {list.map((a) => (
          <button
            key={a.harness}
            type="button"
            className={cx(!!on && (a.harness === on || a.record.id === on) && "on")}
            onClick={() => navigate(pathOf(a))}
            data-testid="agent-row"
          >
            <span className="mk">
              <AgentMark harness={a.harness} />
            </span>
            <span className="grow tt">
              <span className="t-strong one">{a.name}</span>
              <span className="ts one">{a.line}</span>
            </span>
            {a.out ? (
              <span className="btn s">Sign In</span>
            ) : (
              <>
                <Used of={a.limits.session} none={unread(a) ? "No data yet" : ""} />
                <Used of={a.limits.week} />
                <span className="c2 one">{a.on.length > 0 && modelName(modelOf(a))}</span>
              </>
            )}
          </button>
        ))}
      </div>
    </div>
  );
}

const unread = (a: AgentVm) => a.on.length > 0 && !a.limits.session && !a.limits.week && !a.limits.key;

function Used({ of, none = "" }: { of: Limit | undefined; none?: string }) {
  if (!of) return <span className="c1 t-small t3">{none}</span>;
  const pct = Math.round(of.used * 100);
  return (
    <span className="c1">
      <span className="mt">
        <span className="meter-line">
          <b style={{ width: `${Math.min(100, pct)}%` }} />
        </span>
        <span className="num">{pct}%</span>
      </span>
    </span>
  );
}
