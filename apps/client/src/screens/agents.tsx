// Agents: the coordinator's hosts (drag to reorder, failover toggles), each agent's setup, usage and Dev rules,
// and the Add an Agent sheet.
import type { Agent, CoordinatorHost, Settings } from "@app/protocol";
import { Sheet, Toggle } from "@app/ui";
import { useState } from "react";
import { Back, Gb, Grp, MCell, Meter, Mg, PickCell, Popup, SheetFoot, Tbar } from "../kit.tsx";
import {
  clock,
  dayTime,
  harnessName,
  modelName,
  modelsByProvider,
  navigate,
  toast,
  useClient,
  useLoad,
  useView,
  useWide,
} from "../lib.tsx";
import { AddCredentialSheet } from "./credentials.tsx";

const providerOf = (h: string, model = "") =>
  ({
    "claude-code": "anthropic",
    codex: "openai",
    "gemini-cli": "google",
    "grok-build": "xai",
    "computer-use": "anthropic",
  })[h] ?? (model.includes("/") ? (model.split("/")[0] ?? "") : "openrouter");

const harnessList = ["claude-code", "codex", "opencode", "computer-use", "gemini-cli", "grok-build"];
const subscriptionName: Record<string, string> = { anthropic: "Claude subscription", openai: "ChatGPT" };

function modelsFor(harness: string): string[] {
  if (harness === "opencode") return ["qwen/qwen3-coder", "anthropic/claude-opus-5", "openai/gpt-5"];
  return modelsByProvider[providerOf(harness)] ?? [];
}

export function AgentsScreen({ id }: { id?: string }) {
  const agents = useLoad((c) => c.call("agentList", {}, "agents"), []);
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const [add, setAdd] = useState(false);
  const wide = useWide();
  const list = agents.data?.agents ?? [];
  const sel = id && id !== "coordinator" ? list.find((a) => a.id === id) : undefined;
  const showCoord = id === "coordinator" || (!id && wide);
  const host = settings.data?.coordinatorHosts[0];
  const detailOpen = !!sel || showCoord;
  const addSheet = add && (
    <AddAgentSheet
      onClose={() => setAdd(false)}
      onSaved={(a) => {
        setAdd(false);
        agents.reload();
        toast(`${harnessName[a.harness] ?? a.harness} added`);
        navigate(`/agents/${a.id}`);
      }}
    />
  );
  // Phone: one page with the coordinator's hosts, then the agents (iPhone board).
  if (!wide && !id)
    return (
      <>
        <Tbar
          large
          title="Agents"
          left={<Back to="/settings" label="Settings" />}
          right={<Gb icon="plus" label="Add Agent" onClick={() => setAdd(true)} testId="add-agent" />}
        />
        <div className="col vs" style={{ paddingBottom: 120 }}>
          {settings.data && (
            <CoordinatorDetail settings={settings.data} agents={list} onChanged={settings.reload} />
          )}
          {list.length > 0 && (
            <div style={{ padding: "0 16px" }}>
              <Grp head="Agents" testId="agent-list">
                {list.map((a) => (
                  <MCell
                    key={a.id}
                    label={harnessName[a.harness] ?? a.harness}
                    value={modelName(a.model)}
                    onClick={() => navigate(`/agents/${a.id}`)}
                    testId="agent-row"
                  />
                ))}
              </Grp>
            </div>
          )}
        </div>
        {addSheet}
      </>
    );
  return (
    <>
      <Tbar
        title={
          !wide && sel
            ? (harnessName[sel.harness] ?? sel.harness)
            : !wide && id === "coordinator"
              ? "Coordinator"
              : "Agents"
        }
        left={!wide && id && <Back to="/agents" />}
        right={
          <Mg
            items={[
              {
                icon: "plus",
                label: "Add Agent",
                show: wide,
                onClick: () => setAdd(true),
                testId: "add-agent",
              },
            ]}
          />
        }
      />
      <div className="mcols">
        <div
          className={`mlist ${id && !wide ? "hide-mob" : ""}`}
          style={{ width: 280 }}
          data-testid="agent-list"
        >
          <button
            type="button"
            className={`mrow ${showCoord ? "on" : ""}`}
            style={{ alignItems: "center", width: "100%", textAlign: "left" }}
            onClick={() => navigate("/agents/coordinator")}
          >
            <span className="col">
              <b>Coordinator</b>
              <small>
                {host ? `${harnessName[host.harness] ?? host.harness} · ${modelName(host.model)}` : ""}
              </small>
            </span>
          </button>
          <div className="mh" style={{ padding: "14px 10px 4px", fontSize: 11 }}>
            Agents
          </div>
          {list.map((a) => (
            <button
              type="button"
              key={a.id}
              className={`mrow ${sel?.id === a.id ? "on" : ""}`}
              style={{ alignItems: "center", width: "100%", textAlign: "left" }}
              onClick={() => navigate(`/agents/${a.id}`)}
              data-testid="agent-row"
            >
              <span className="col" style={{ minWidth: 0 }}>
                <b>{harnessName[a.harness] ?? a.harness}</b>
                <small>{modelName(a.model)}</small>
              </span>
            </button>
          ))}
        </div>
        {detailOpen && (
          <div className="mdet">
            {sel ? (
              <AgentDetail a={sel} onChanged={agents.reload} />
            ) : (
              settings.data && (
                <CoordinatorDetail settings={settings.data} agents={list} onChanged={settings.reload} />
              )
            )}
          </div>
        )}
      </div>
      {addSheet}
    </>
  );
}

function hostWords(h: CoordinatorHost) {
  if (h.noLogin) return `No login for ${modelName(h.model)}`;
  const p = providerOf(h.harness, h.model);
  return `${modelName(h.model)} · ${h.login === "api_key" ? "API key" : (subscriptionName[p] ?? "Subscription")}`;
}

function CoordinatorDetail({
  settings,
  agents,
  onChanged,
}: {
  settings: Settings;
  agents: Agent[];
  onChanged: () => void;
}) {
  const c = useClient();
  const [drag, setDrag] = useState<number | null>(null);
  const [sheet, setSheet] = useState<number | "new" | null>(null);
  const save = async (patch: Partial<Settings>) => {
    try {
      await c.request("settingsSet", { ...settings, ...patch });
      onChanged();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const hosts = settings.coordinatorHosts;
  const move = (from: number, to: number) => {
    const next = [...hosts];
    const [h] = next.splice(from, 1);
    if (h) next.splice(to, 0, h);
    void save({ coordinatorHosts: next });
  };
  return (
    <div className="col pdet" style={{ gap: 16, maxWidth: 640 }} data-testid="coordinator-detail">
      <b style={{ fontSize: 18 }} className="wide-only">
        Coordinator
      </b>
      <Grp head="Hosts" testId="hosts">
        {hosts.map((h, i) => (
          // biome-ignore lint/a11y/useSemanticElements: draggable row
          <div
            // biome-ignore lint/suspicious/noArrayIndexKey: hosts are ordered
            key={i}
            role="button"
            tabIndex={0}
            className="mcell"
            draggable
            onDragStart={() => setDrag(i)}
            onDragOver={(e) => e.preventDefault()}
            onDrop={() => {
              if (drag !== null && drag !== i) move(drag, i);
              setDrag(null);
            }}
            onClick={() => setSheet(i)}
            onKeyDown={(e) => {
              if (e.key === "ArrowUp" && i > 0) move(i, i - 1);
              if (e.key === "ArrowDown" && i < hosts.length - 1) move(i, i + 1);
              if (e.key === "Enter") setSheet(i);
            }}
            data-testid="host"
            style={{ cursor: "grab", opacity: drag === i ? 0.5 : 1 }}
          >
            <span>{harnessName[h.harness] ?? h.harness}</span>
            <span className="v" style={{ display: "flex", gap: 14, alignItems: "center" }}>
              {hostWords(h)}
              <span className="grip" />
            </span>
          </div>
        ))}
        <MCell
          label={<span style={{ color: "#fff" }}>Add Host…</span>}
          onClick={() => setSheet("new")}
          testId="add-host"
        />
      </Grp>
      <Grp>
        <MCell
          label="Switch on limit or error"
          right={
            <Toggle
              on={settings.switchOnLimit}
              label="Switch on limit or error"
              onChange={(v) => void save({ switchOnLimit: v })}
            />
          }
        />
        <MCell
          label="Switch back after reset"
          right={
            <Toggle
              on={settings.switchBackAfterReset}
              label="Switch back after reset"
              onChange={(v) => void save({ switchBackAfterReset: v })}
            />
          }
        />
      </Grp>
      {sheet !== null && (
        <HostSheet
          host={sheet === "new" ? undefined : hosts[sheet]}
          canRemove={hosts.length > 1}
          agents={agents}
          onClose={() => setSheet(null)}
          onSave={(h) => {
            const next = [...hosts];
            if (sheet === "new") next.push(h);
            else next[sheet] = h;
            setSheet(null);
            void save({ coordinatorHosts: next });
          }}
          onRemove={() => {
            if (sheet === "new") return;
            setSheet(null);
            void save({ coordinatorHosts: hosts.filter((_, j) => j !== sheet) });
          }}
        />
      )}
    </div>
  );
}

function HostSheet({
  host,
  canRemove,
  onClose,
  onSave,
  onRemove,
}: {
  host?: CoordinatorHost;
  canRemove: boolean;
  agents: Agent[];
  onClose: () => void;
  onSave: (h: CoordinatorHost) => void;
  onRemove: () => void;
}) {
  const [harness, setHarness] = useState(host?.harness ?? "claude-code");
  const models = modelsFor(harness);
  const [model, setModel] = useState(host?.model ?? models[0] ?? "");
  const [login, setLogin] = useState(host?.login ?? "subscription");
  const prov = providerOf(harness, model);
  const logins = [
    ...(harness !== "opencode" || prov === "openai"
      ? [{ value: "subscription", label: subscriptionName[prov] ?? "Subscription" }]
      : []),
    { value: "api_key", label: "API key" },
  ];
  const loginValue = logins.some((l) => l.value === login) ? login : "api_key";
  return (
    <Sheet title={host ? "Host" : "Add Host"} onClose={onClose}>
      <Grp>
        <MCell
          label="Agent"
          right={
            <Popup
              label="Agent"
              value={harness}
              onChange={(h) => {
                setHarness(h);
                setModel(modelsFor(h)[0] ?? "");
              }}
              options={["claude-code", "codex", "opencode"].map((h) => ({
                value: h,
                label: harnessName[h] ?? h,
              }))}
            />
          }
        />
        <MCell
          label="Model"
          right={
            <Popup
              label="Model"
              value={model}
              onChange={setModel}
              options={models.map((m) => ({ value: m, label: modelName(m) }))}
            />
          }
        />
        <MCell
          label="Login"
          right={<Popup label="Login" value={loginValue} onChange={setLogin} options={logins} />}
        />
      </Grp>
      <SheetFoot
        left={
          host &&
          canRemove && (
            <button type="button" className="mbtn lg dest" onClick={onRemove}>
              Remove Host
            </button>
          )
        }
        onBack={onClose}
        primary={host ? "Save" : "Add Host"}
        onPrimary={() =>
          onSave({
            $typeName: "protocol.v1.CoordinatorHost",
            harness,
            model,
            login: loginValue,
            noLogin: false,
          } as CoordinatorHost)
        }
      />
    </Sheet>
  );
}

function AgentDetail({ a, onChanged }: { a: Agent; onChanged: () => void }) {
  const c = useClient();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), [a.id]);
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const save = async (patch: Partial<Agent>) => {
    try {
      await c.request("agentSet", { agent: { ...a, ...patch } });
      onChanged();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const prov = providerOf(a.harness, a.model);
  const sub = creds.data?.credentials.find((cr) => cr.kind === "claude_token");
  const key = creds.data?.credentials.find(
    (cr) => cr.kind === "api_key" && (cr.provider === prov || cr.name === a.loginEnv),
  );
  const login =
    a.login === "api_key"
      ? `${a.loginEnv || key?.name || "API key"}`
      : prov === "anthropic" && sub
        ? `Claude subscription${Number(sub.expiresMs) ? ` · expires ${new Date(Number(sub.expiresMs)).toLocaleDateString([], { month: "short", day: "numeric", year: "numeric" })}` : ""}`
        : (subscriptionName[prov] ?? "Subscription");
  const usage = fleet.usage.filter(
    (u) =>
      u.login.startsWith(`${a.harness}:subscription`) ||
      (u.provider === prov && u.login.endsWith(":subscription")),
  );
  const machines = fleet.machines.filter(
    (m) => m.status === "approved" && (!a.machines.length || a.machines.includes(m.name)),
  );
  const models = modelsFor(a.harness);
  return (
    <div className="col pdet" style={{ gap: 16, maxWidth: 640 }} data-testid="agent-detail">
      <b style={{ fontSize: 18 }} className="wide-only">
        {harnessName[a.harness] ?? a.harness}
      </b>
      <Grp head="Setup">
        <MCell
          label="Model"
          right={
            <Popup
              label="Model"
              value={a.model}
              onChange={(m) => void save({ model: m })}
              options={[...new Set([a.model, ...models])]
                .filter(Boolean)
                .map((m) => ({ value: m, label: modelName(m) }))}
              testId="agent-model"
            />
          }
        />
        <MCell label="Login" value={login} />
        {a.login !== "api_key" && key && (
          <MCell label="Fallback" value={`${key.name} · $${settings.data?.dailySpendCapUsd ?? 20} a day`} />
        )}
        <MCell label="Runs on" value={machines.map((m) => m.name).join(", ") || "None"} />
        <MCell
          label="Threads at once"
          right={
            <Popup
              label="Threads at once"
              value={String(a.maxParallel)}
              onChange={(v) => void save({ maxParallel: Number(v) })}
              options={["1", "2", "3", "4", "5"].map((n) => ({ value: n, label: n }))}
            />
          }
        />
      </Grp>
      {a.login !== "api_key" && usage.length > 0 && (
        <Grp head="Usage" testId="usage">
          {usage.map((u) => (
            <Meter
              key={u.login + u.window}
              label={u.window === "7d" || u.window === "week" ? "Weekly limit" : "5-hour limit"}
              value={`${Math.round(u.utilization * 100)}%${u.resetsMs ? ` · resets ${u.window === "7d" ? dayTime(u.resetsMs) : clock(u.resetsMs)}` : ""}`}
              pct={u.utilization * 100}
            />
          ))}
        </Grp>
      )}
      <Grp head="Without asking, on Dev">
        <MCell
          label="Run tests and linters"
          right={
            <Toggle
              on={a.autoTests}
              label="Run tests and linters"
              onChange={(v) => void save({ autoTests: v })}
            />
          }
        />
        <MCell
          label="Edit files and open PRs"
          right={
            <Toggle
              on={a.autoEdits}
              label="Edit files and open PRs"
              onChange={(v) => void save({ autoEdits: v })}
            />
          }
        />
        <MCell
          label="Install packages"
          right={
            <Toggle
              on={a.autoPackages}
              label="Install packages"
              onChange={(v) => void save({ autoPackages: v })}
            />
          }
        />
      </Grp>
    </div>
  );
}

/** Add an Agent: harness, model and key, defaults. */
function AddAgentSheet({ onClose, onSaved }: { onClose: () => void; onSaved: (a: Agent) => void }) {
  const c = useClient();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), []);
  const [step, setStep] = useState(0);
  const [harness, setHarness] = useState("opencode");
  const [model, setModel] = useState(modelsFor("opencode")[0] ?? "");
  const [login, setLogin] = useState("api_key");
  const [loginEnv, setLoginEnv] = useState("");
  const [machines, setMachines] = useState<string[]>([]);
  const [auto, setAuto] = useState({ autoTests: true, autoEdits: true, autoPackages: false });
  const [max, setMax] = useState(2);
  const [newKey, setNewKey] = useState(false);
  const [err, setErr] = useState("");
  const keys = (creds.data?.credentials ?? []).filter((cr) => cr.kind === "api_key");
  const approved = fleet.machines.filter((m) => m.status === "approved");
  const hasSub = harness === "claude-code" || harness === "codex" || harness === "computer-use";
  const save = async () => {
    try {
      const r = await c.call(
        "agentSet",
        {
          agent: {
            id: "",
            harness,
            model,
            login,
            loginEnv: login === "api_key" ? loginEnv : "",
            machines: machines.length === approved.length ? [] : machines,
            maxParallel: max,
            ...auto,
          },
        },
        "agents",
      );
      const a = r.agents.at(-1);
      if (a) onSaved(a);
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  return (
    <Sheet title="Add an Agent" onClose={onClose} steps={{ count: 3, current: step }}>
      <div className="col" style={{ gap: 14 }} data-testid="add-agent-sheet">
        {step === 0 && (
          <Grp head="Harness">
            {harnessList.map((h) => (
              <PickCell
                key={h}
                label={harnessName[h] ?? h}
                on={harness === h}
                onPick={() => {
                  setHarness(h);
                  setModel(modelsFor(h)[0] ?? "");
                  setLogin(
                    h === "claude-code" || h === "codex" || h === "computer-use" ? "subscription" : "api_key",
                  );
                }}
                testId={`harness-${h}`}
              />
            ))}
          </Grp>
        )}
        {step === 1 && (
          <>
            <Grp head="Model">
              {modelsFor(harness).map((m) => (
                <PickCell key={m} label={modelName(m)} on={model === m} onPick={() => setModel(m)} />
              ))}
            </Grp>
            <Grp head="Key">
              {hasSub && (
                <PickCell
                  label={subscriptionName[providerOf(harness)] ?? "Subscription"}
                  on={login === "subscription"}
                  onPick={() => setLogin("subscription")}
                />
              )}
              {keys.map((k) => (
                <PickCell
                  key={`${k.name}:${k.env}`}
                  label={<span className="mono">{k.name}</span>}
                  on={login === "api_key" && loginEnv === k.name}
                  onPick={() => {
                    setLogin("api_key");
                    setLoginEnv(k.name);
                  }}
                />
              ))}
              <MCell
                label={<span style={{ color: "#fff" }}>Add a New Key…</span>}
                onClick={() => setNewKey(true)}
              />
            </Grp>
          </>
        )}
        {step === 2 && (
          <>
            <div className="grid2">
              <Grp head="Can run on">
                {approved.map((m) => (
                  <MCell
                    key={m.id}
                    label={m.name}
                    right={
                      <Toggle
                        on={machines.includes(m.name)}
                        label={m.name}
                        onChange={(on) =>
                          setMachines(on ? [...machines, m.name] : machines.filter((x) => x !== m.name))
                        }
                      />
                    }
                  />
                ))}
              </Grp>
              <Grp head="Without asking, on Dev">
                <MCell
                  label="Run tests and linters"
                  right={
                    <Toggle
                      on={auto.autoTests}
                      label="Run tests and linters"
                      onChange={(v) => setAuto({ ...auto, autoTests: v })}
                    />
                  }
                />
                <MCell
                  label="Edit files, open PRs"
                  right={
                    <Toggle
                      on={auto.autoEdits}
                      label="Edit files, open PRs"
                      onChange={(v) => setAuto({ ...auto, autoEdits: v })}
                    />
                  }
                />
                <MCell
                  label="Install packages"
                  right={
                    <Toggle
                      on={auto.autoPackages}
                      label="Install packages"
                      onChange={(v) => setAuto({ ...auto, autoPackages: v })}
                    />
                  }
                />
              </Grp>
            </div>
            <Grp>
              <MCell
                label="Threads at once"
                right={
                  <Popup
                    label="Threads at once"
                    value={String(max)}
                    onChange={(v) => setMax(Number(v))}
                    options={["1", "2", "3", "4", "5"].map((n) => ({ value: n, label: n }))}
                  />
                }
              />
            </Grp>
          </>
        )}
        {err && <p className="err">{err}</p>}
        <SheetFoot
          back={step ? "Back" : "Cancel"}
          onBack={() => (step ? setStep(step - 1) : onClose())}
          primary={step === 2 ? "Add Agent" : "Continue"}
          disabled={step === 1 && (!model || (login === "api_key" && !loginEnv))}
          onPrimary={() => {
            if (step === 1 && !machines.length) setMachines(approved.map((m) => m.name));
            if (step === 2) void save();
            else setStep(step + 1);
          }}
        />
      </div>
      {newKey && (
        <AddCredentialSheet
          initialKind="api_key"
          onClose={() => setNewKey(false)}
          onSaved={(k) => {
            setNewKey(false);
            creds.reload();
            setLogin("api_key");
            setLoginEnv(k.split(":")[1] ?? "");
          }}
        />
      )}
    </Sheet>
  );
}
