import type { Settings } from "@app/protocol";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Meter } from "../../components/form/Meter.tsx";
import { useLoad, useView } from "../../hooks/useClient.ts";
import { clock, dayTime } from "../../lib/format.ts";
import { harnessName } from "../../lib/names.ts";
import { Advanced } from "./Advanced.tsx";
import type { Save } from "./General.tsx";

const providerName: Record<string, string> = {
  anthropic: "Claude",
  openai: "OpenAI",
  google: "Gemini",
  xai: "Grok",
  openrouter: "OpenRouter",
};

/** "Claude · subscription · 5-hour limit": which sign-in or key a meter is for, in words. */
function meterName(login: string, provider: string, window: string): string {
  const who = providerName[provider] ?? (provider || login);
  const kind = login.endsWith(":api_key") ? "API key" : "subscription";
  const span = window === "7d" || window === "week" ? "weekly limit" : window ? "5-hour limit" : "";
  return [who, kind, span].filter(Boolean).join(" · ");
}

/**
 * Usage: one meter per subscription or key, as your computers report them, then the limits. The page shows what a
 * sign-in has left and nothing of the sign-in itself.
 */
export function Usage({ s, save }: { s: Settings; save: Save }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const machines = useLoad((c) => c.call("machineList", {}, "machines"), []);
  // Each agent, with the workers it is signed in on.
  const on = new Map<string, string[]>();
  for (const m of machines.data?.machines ?? [])
    for (const si of m.signIns)
      if (si.state === "yes") on.set(si.harness, [...(on.get(si.harness) ?? []), m.name]);
  const meters = fleet.usage.toSorted((a, b) => a.login.localeCompare(b.login));
  return (
    <>
      <Grp head="Subscriptions and keys" testId="usage-meters">
        {meters.map((u) => {
          const key = u.login.endsWith(":api_key");
          const weekly = u.window === "7d" || u.window === "week";
          const reset = u.resetsMs ? ` · resets ${weekly ? dayTime(u.resetsMs) : clock(u.resetsMs)}` : "";
          const running = u.running ? ` · ${u.running} running` : "";
          const spent = `${u.spendTodayUsd.toFixed(2)} of ${u.spendCapUsd.toFixed(0)} dollars today`;
          return (
            <Meter
              key={u.login + u.window}
              label={meterName(u.login, u.provider, u.window)}
              value={key ? `${spent}${running}` : `${Math.round(u.utilization * 100)}%${reset}${running}`}
              pct={key && u.spendCapUsd ? (u.spendTodayUsd / u.spendCapUsd) * 100 : u.utilization * 100}
            />
          );
        })}
        {meters.length === 0 && <MCell label="No usage reported yet" testId="usage-empty" />}
      </Grp>
      <div>
        <div className="mh">Limits</div>
        <Advanced s={s} save={save} />
      </div>
      <Grp head="Signed in on" testId="usage-signins">
        {[...on]
          .toSorted(([a], [b]) => a.localeCompare(b))
          .map(([h, names]) => (
            <MCell
              key={h}
              label={harnessName[h] ?? h}
              value={names.toSorted((a, b) => a.localeCompare(b)).join(", ")}
              testId={`usage-signin-${h}`}
            />
          ))}
        {on.size === 0 && <MCell label="No worker says it is signed in" testId="usage-signins-empty" />}
      </Grp>
    </>
  );
}
