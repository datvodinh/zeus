import type { Settings } from "@app/protocol";
import { Icon, type IconName, Toggle } from "@app/ui";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useAuth } from "../../hooks/useAuth.ts";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { useWide } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { Accounts } from "./Accounts.tsx";
import { Advanced } from "./Advanced.tsx";
import { Appearance } from "./Appearance.tsx";
import { Approvals } from "./Approvals.tsx";
import { Agents } from "./agents/Agents.tsx";
import { Backup } from "./Backup.tsx";
import { General } from "./General.tsx";
import { quiet, quietLabel } from "./options.ts";
import { Usage } from "./Usage.tsx";

const tabs: { id: string; label: string; icon: IconName }[] = [
  { id: "usage", label: "Usage", icon: "sliders" },
  { id: "agents", label: "Agents", icon: "cpu" },
  { id: "general", label: "General", icon: "gear" },
  { id: "accounts", label: "Accounts", icon: "users" },
  { id: "approvals", label: "Approvals", icon: "shield" },
  { id: "backup", label: "Backup", icon: "lock" },
  { id: "advanced", label: "Advanced", icon: "sliders" },
];

// Settings: Usage (meters and limits), Agents (the coordinator's hosts, each agent's setup), General, Accounts, Approvals (how you approve, defaults by environment, standing rules), Advanced.
export function SettingsScreen({ tab: tabArg, id }: { tab?: string; id?: string }) {
  const tab = tabArg ?? "approvals";
  const wide = useWide();
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const c = useClient();
  const save = async (patch: Partial<Settings>) => {
    if (!settings.data) return;
    try {
      await c.request("settingsSet", { ...settings.data, ...patch });
      settings.reload();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const cur = tabs.find((t) => t.id === tab) ?? tabs.find((t) => t.id === "approvals");
  const body = settings.data && (
    <div
      className="col vs"
      style={{ padding: wide ? "18px 28px" : "0 16px 120px", gap: wide ? 16 : 22 }}
      data-testid={`settings-${cur?.id}`}
    >
      {cur?.id === "usage" && <Usage s={settings.data} save={save} />}
      {cur?.id === "agents" && <Agents s={settings.data} id={id} reload={settings.reload} />}
      {cur?.id === "general" && <General s={settings.data} save={save} />}
      {cur?.id === "accounts" && <Accounts />}
      {cur?.id === "approvals" && <Approvals s={settings.data} save={save} />}
      {cur?.id === "backup" && <Backup />}
      {cur?.id === "advanced" && <Advanced s={settings.data} save={save} />}
    </div>
  );
  const strip = (
    <div className="row" style={{ gap: 2, justifyContent: "center" }} role="tablist">
      {tabs.map((t) => (
        <button
          type="button"
          role="tab"
          aria-selected={t.id === cur?.id}
          key={t.id}
          className="col"
          onClick={() => navigate(`/settings/${t.id}`, true)}
          style={{
            alignItems: "center",
            gap: 3,
            width: 84,
            height: 52,
            justifyContent: "center",
            borderRadius: 12,
            fontSize: 11,
            background: t.id === cur?.id ? "rgb(var(--ov) / calc(12% * var(--ovk)))" : undefined,
          }}
          data-testid={`tab-${t.id}`}
        >
          <Icon name={t.icon} />
          {t.label}
        </button>
      ))}
    </div>
  );
  if (!wide && !tabArg) return <PhoneSettings />;
  if (!wide)
    return (
      <>
        <Tbar
          title={cur?.label ?? "Settings"}
          left={
            id ? (
              <Back to={`/settings/${cur?.id}`} label={cur?.label} />
            ) : (
              <Back to="/settings" label="Settings" />
            )
          }
        />
        {body}
      </>
    );
  return (
    <div className="setwin-wrap">
      <div className="setwin" data-testid="settings">
        <div className="col" style={{ alignItems: "center", paddingTop: 14, gap: 8 }}>
          <div className="row" style={{ width: "100%", padding: "0 14px" }}>
            <button
              type="button"
              className="gbtn"
              aria-label="Close"
              style={{ width: 28, height: 28 }}
              onClick={() => history.back()}
            >
              <Icon name="x" size="s" />
            </button>
            <span className="sp" />
            <b style={{ fontSize: 13 }}>{cur?.label}</b>
            <span className="sp" />
            <span style={{ width: 28 }} />
          </div>
          {strip}
        </div>
        {body}
      </div>
    </div>
  );
}

/** Phone Settings (iPhone board): you, Workers / Agents / Connections, accounts, approvals. */
function PhoneSettings() {
  const c = useClient();
  const { auth } = useAuth();
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const agents = useLoad((c) => c.call("agentList", {}, "agents"), []);
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), []);
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const s = settings.data;
  const save = async (patch: Partial<Settings>) => {
    if (!s) return;
    try {
      await c.request("settingsSet", { ...s, ...patch });
      settings.reload();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const list = creds.data?.credentials ?? [];
  const ai = [
    list.some((x) => x.kind === "claude_token" || x.provider === "anthropic") && "Anthropic",
    list.some((x) => x.provider === "openai") && "OpenAI",
    list.some((x) => x.provider === "openrouter" || (x.kind === "api_key" && !x.provider)) && "API key",
  ]
    .filter(Boolean)
    .join(", ");
  const initials = (auth.name || auth.email || "?")
    .split(/\s+/)
    .map((w) => w[0]?.toUpperCase())
    .join("")
    .slice(0, 2);
  return (
    <>
      <Tbar large title="Settings" left={<Back to="/" label="Projects" />} />
      <div className="col vs" style={{ padding: "0 16px 120px", gap: 22 }} data-testid="settings-phone">
        <div className="mgrp">
          <button
            type="button"
            className="mcell"
            style={{ width: "100%", textAlign: "left", minHeight: 78 }}
            onClick={() => navigate("/settings/accounts")}
            data-testid="profile"
          >
            <span
              style={{
                width: 54,
                height: 54,
                borderRadius: "50%",
                background: "var(--bg4)",
                display: "grid",
                placeItems: "center",
                fontWeight: 600,
                fontSize: 20,
              }}
            >
              {initials}
            </span>
            <b style={{ fontSize: 20, fontWeight: 600 }}>{auth.name || auth.email}</b>
            <span className="v">
              <Icon name="chevR" size="s" />
            </span>
          </button>
        </div>
        <Appearance />
        <Grp>
          <MCell
            label="Workers"
            value={String(fleet.machines.filter((m) => m.status === "approved").length)}
            onClick={() => navigate("/workers")}
            testId="go-machines"
          />
          <MCell
            label="Agents"
            value={String(agents.data?.agents.length ?? 0)}
            onClick={() => navigate("/settings/agents")}
            testId="go-agents"
          />
          <MCell
            label="Connections"
            value={String(list.length)}
            onClick={() => navigate("/connections")}
            testId="go-credentials"
          />
        </Grp>
        <Grp>
          <MCell label="AI Accounts" value={ai || "None"} onClick={() => navigate("/connections")} />
          <MCell label="GitHub" value={auth.github || "—"} onClick={() => navigate("/settings/accounts")} />
        </Grp>
        {s && (
          <>
            <Grp head="Approvals">
              <MCell
                label="Quiet Hours"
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
              <MCell
                label="Face ID for Production"
                right={
                  <Toggle
                    on={s.approveProdWith !== "hold"}
                    label="Face ID for Production"
                    onChange={(v) => void save({ approveProdWith: v ? "hold_passkey" : "hold" })}
                  />
                }
              />
              <MCell
                label="Approval Rules"
                onClick={() => navigate("/settings/approvals")}
                value={<Icon name="chevR" size="s" />}
              />
            </Grp>
            <Grp>
              <MCell
                label="Usage"
                onClick={() => navigate("/settings/usage")}
                value={<Icon name="chevR" size="s" />}
                testId="go-usage"
              />
              <MCell
                label="General"
                onClick={() => navigate("/settings/general")}
                value={<Icon name="chevR" size="s" />}
              />
              <MCell
                label="Backup"
                onClick={() => navigate("/settings/backup")}
                value={<Icon name="chevR" size="s" />}
              />
              <MCell
                label="Advanced"
                onClick={() => navigate("/settings/advanced")}
                value={<Icon name="chevR" size="s" />}
              />
            </Grp>
          </>
        )}
      </div>
    </>
  );
}
