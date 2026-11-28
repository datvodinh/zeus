import type { Agent } from "@app/protocol";
import { Toggle } from "@app/ui";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Meter } from "../../components/form/Meter.tsx";
import { ModelPopup } from "../../components/form/ModelPopup.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { clock, dayTime } from "../../lib/format.ts";
import { harnessName } from "../../lib/names.ts";
import { toast } from "../../lib/toast.ts";
import { providerOf, subscriptionName } from "./agents.ts";

export function AgentDetail({ a, onChanged }: { a: Agent; onChanged: () => void }) {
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
  return (
    <div className="col pdet" style={{ gap: 16, maxWidth: 640 }} data-testid="agent-detail">
      <b style={{ fontSize: 18 }} className="wide-only">
        {harnessName[a.harness] ?? a.harness}
      </b>
      <Grp head="Setup">
        <MCell
          label="Model"
          right={
            <ModelPopup
              harness={a.harness}
              value={a.model}
              onChange={(m) => void save({ model: m })}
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
