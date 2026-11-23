// Settings: General, Accounts, Approvals (daily brief, how you approve, defaults by environment, standing rules), Advanced.
import { addPasskey, oauthURL, signOut } from "@app/client";
import type { Settings } from "@app/protocol";
import { Icon, type IconName, Toggle } from "@app/ui";
import { useState } from "react";
import { useAuth } from "../ctx.tsx";
import { Back, Grp, MCell, Popup, Tbar } from "../kit.tsx";
import {
  harnessName,
  modelName,
  navigate,
  toast,
  useClient,
  useLoad,
  useNow,
  useView,
  useWide,
} from "../lib.tsx";

const tabs: { id: string; label: string; icon: IconName }[] = [
  { id: "general", label: "General", icon: "gear" },
  { id: "accounts", label: "Accounts", icon: "users" },
  { id: "approvals", label: "Approvals", icon: "shield" },
  { id: "advanced", label: "Advanced", icon: "sliders" },
];

const hours = Array.from({ length: 24 }, (_, h) => `${String(h).padStart(2, "0")}:00`);
const hourLabel = (v: string) => {
  const h = Number(v.slice(0, 2));
  return `${h % 12 || 12}:00 ${h < 12 ? "AM" : "PM"}`;
};
const quiet = ["", "21:00-07:00", "22:00-07:00", "23:00-08:00"];
const quietLabel = (v: string) =>
  v
    ? v
        .split("-")
        .map((x) => hourLabel(x).replace(":00", ""))
        .join(" – ")
    : "Off";
const topicSets: Record<string, string[]> = {
  "threads,approvals": ["threads", "approvals"],
  "threads,approvals,usage": ["threads", "approvals", "usage"],
  "threads,approvals,usage,schedules": ["threads", "approvals", "usage", "schedules"],
  "": [],
};
const topicLabel = (k: string) =>
  k
    ? k
        .split(",")
        .map((t) => t[0]?.toUpperCase() + t.slice(1))
        .join(", ")
    : "Off";
const envModes = [
  { value: "ask_risky", label: "Ask for risky steps" },
  { value: "ask_installs", label: "Ask for installs and deploys" },
  { value: "ask_every", label: "Ask every step" },
];

export function SettingsScreen({ tab: tabArg }: { tab?: string }) {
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
  const cur = tabs.find((t) => t.id === tab) ?? tabs[2];
  const body = settings.data && (
    <div
      className="col vs"
      style={{ padding: wide ? "18px 28px" : "0 16px 120px", gap: wide ? 16 : 22 }}
      data-testid={`settings-${cur?.id}`}
    >
      {cur?.id === "general" && <General s={settings.data} save={save} />}
      {cur?.id === "accounts" && <Accounts />}
      {cur?.id === "approvals" && <Approvals s={settings.data} save={save} />}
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
            background: t.id === cur?.id ? "rgb(255 255 255/12%)" : undefined,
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
        <Tbar title={cur?.label ?? "Settings"} left={<Back to="/settings" label="Settings" />} />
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

type Save = (p: Partial<Settings>) => Promise<void>;

function General({ s, save }: { s: Settings; save: Save }) {
  const zones = (Intl as unknown as { supportedValuesOf?: (k: string) => string[] }).supportedValuesOf?.(
    "timeZone",
  ) ?? [s.timeZone];
  return (
    <Grp>
      <MCell
        label="Time zone"
        right={
          <Popup
            label="Time zone"
            value={s.timeZone}
            onChange={(v) => void save({ timeZone: v })}
            options={[...new Set([s.timeZone, ...zones])].map((z) => ({ value: z, label: z }))}
          />
        }
      />
      <MCell
        label="Model for new threads"
        right={
          <Popup
            label="Model for new threads"
            value={s.defaultWorkerModel}
            onChange={(v) => void save({ defaultWorkerModel: v })}
            options={["opus", "sonnet", "haiku"].map((m) => ({ value: m, label: modelName(m) }))}
          />
        }
      />
    </Grp>
  );
}

function Accounts() {
  const { auth, refresh } = useAuth();
  const [codes, setCodes] = useState<string[]>([]);
  return (
    <>
      <Grp head="Sign in">
        <MCell label="Email" value={auth.email || "—"} />
        <MCell
          label="GitHub"
          right={
            auth.github ? (
              <span className="v">{auth.github}</span>
            ) : auth.providers.github ? (
              <a className="mbtn" style={{ marginLeft: "auto" }} href={oauthURL("github")}>
                Connect
              </a>
            ) : (
              <span className="v">—</span>
            )
          }
        />
        {auth.providers.apple && (
          <MCell
            label="Apple"
            right={
              auth.apple ? (
                <span className="v">Connected</span>
              ) : (
                <a className="mbtn" style={{ marginLeft: "auto" }} href={oauthURL("apple")}>
                  Connect
                </a>
              )
            }
          />
        )}
      </Grp>
      <Grp head="Passkeys">
        <MCell
          label={auth.passkeys ? `${auth.passkeys} passkey${auth.passkeys === 1 ? "" : "s"}` : "No passkey"}
          right={
            <button
              type="button"
              className="mbtn"
              style={{ marginLeft: "auto" }}
              data-testid="add-passkey"
              onClick={async () => {
                try {
                  const r = await addPasskey(undefined, navigator.platform);
                  setCodes(r.recoveryCodes ?? []);
                  toast("Passkey added");
                  await refresh();
                } catch (e) {
                  toast((e as Error).message);
                }
              }}
            >
              Add Passkey
            </button>
          }
        />
      </Grp>
      {codes.length > 0 && (
        <Grp head="Recovery codes">
          <div
            className="cmdbox"
            style={{ borderRadius: 0, flexDirection: "column", alignItems: "flex-start" }}
            data-testid="recovery-codes"
          >
            {codes.map((c) => (
              <span key={c}>{c}</span>
            ))}
          </div>
        </Grp>
      )}
      <div>
        <button
          type="button"
          className="mbtn dest"
          onClick={async () => {
            await signOut();
            location.href = "/";
          }}
          data-testid="sign-out"
        >
          Sign Out
        </button>
      </div>
    </>
  );
}

function Approvals({ s, save }: { s: Settings; save: Save }) {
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
                value={s.envDefaults[e] ?? "ask_risky"}
                onChange={(v) => void save({ envDefaults: { ...s.envDefaults, [e]: v } })}
                options={e === "prod" ? envModes.filter((m) => m.value === "ask_every") : envModes}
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
                value={s.envInbound?.[e] || (e === "prod" ? "ask" : "accept")}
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

function Advanced({ s, save }: { s: Settings; save: Save }) {
  return (
    <Grp>
      <MCell
        label="Threads at once per subscription"
        right={
          <Popup
            label="Threads at once"
            value={String(s.maxParallelPerSubscription)}
            onChange={(v) => void save({ maxParallelPerSubscription: Number(v) })}
            options={["1", "2", "3", "4", "5", "8"].map((n) => ({ value: n, label: n }))}
          />
        }
      />
      <MCell
        label="API key spend a day"
        right={
          <Popup
            label="API key spend a day"
            value={String(s.dailySpendCapUsd)}
            onChange={(v) => void save({ dailySpendCapUsd: Number(v) })}
            options={["0", "5", "10", "20", "50", "100"].map((n) => ({
              value: n,
              label: n === "0" ? "No API key use" : `$${n}`,
            }))}
          />
        }
      />
    </Grp>
  );
}

/** Phone Settings (iPhone board): you, Machines / Agents / Credentials, accounts, the coordinator's brief, approvals. */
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
  const topics = s?.briefTopics.join(",") ?? "";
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
        <Grp>
          <MCell
            label="Machines"
            value={String(fleet.machines.filter((m) => m.status === "approved").length)}
            onClick={() => navigate("/machines")}
            testId="go-machines"
          />
          <MCell
            label="Agents"
            value={String(agents.data?.agents.length ?? 0)}
            onClick={() => navigate("/agents")}
            testId="go-agents"
          />
          <MCell
            label="Credentials"
            value={String(list.length)}
            onClick={() => navigate("/credentials")}
            testId="go-credentials"
          />
        </Grp>
        <Grp>
          <MCell label="AI Accounts" value={ai || "None"} onClick={() => navigate("/credentials")} />
          <MCell label="GitHub" value={auth.github || "—"} onClick={() => navigate("/settings/accounts")} />
        </Grp>
        {s && (
          <>
            <Grp head="Coordinator">
              <MCell
                label="Daily Brief"
                right={
                  <Popup
                    label="Daily brief"
                    value={s.briefTime}
                    onChange={(v) => void save({ briefTime: v })}
                    options={[
                      { value: "", label: "Off" },
                      ...hours.map((h) => ({ value: h, label: hourLabel(h) })),
                    ]}
                  />
                }
              />
              <MCell
                label="Brief Topics"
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
                label="General"
                onClick={() => navigate("/settings/general")}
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
