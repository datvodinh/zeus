// Credentials: grouped by environment, detail with lease bars and scope, and the Add a Credential sheet.
import type { CredentialInfo } from "@app/protocol";
import { Icon, Segmented, Sheet, Toggle } from "@app/ui";
import { useState } from "react";
import {
  Back,
  Field,
  Gb,
  Grp,
  MCell,
  Meter,
  Mg,
  PickCell,
  Popup,
  SearchField,
  SheetFoot,
  Tbar,
} from "../kit.tsx";
import {
  envWord,
  harnessName,
  minutesLeft,
  navigate,
  toast,
  useClient,
  useLoad,
  useNow,
  useView,
  useWide,
} from "../lib.tsx";

export const kindName: Record<string, string> = {
  claude_token: "Claude subscription",
  github_token: "GitHub",
  api_key: "API key",
  env_var: "Environment variable",
  ssh_key: "SSH key",
  login: "Login",
  secret: "Secret",
};

const keyOf = (c: { kind: string; name: string; env: string }) => `${c.kind}:${c.name}:${c.env}`;

const leaseLengths = [
  { value: "900", label: "15 min" },
  { value: "3600", label: "1 hour" },
  { value: "14400", label: "4 hours" },
  { value: "86400", label: "1 day" },
];

function lengthLabel(s: number) {
  return (
    leaseLengths.find((l) => Number(l.value) === s)?.label ?? (s ? `${Math.round(s / 60)} min` : "1 hour")
  );
}

export function CredentialsScreen({ sel }: { sel?: string }) {
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), [sel]);
  const now = useNow(30000);
  const [q, setQ] = useState("");
  const [add, setAdd] = useState(false);
  const wide = useWide();
  const list = (creds.data?.credentials ?? []).filter((c) => c.name.toLowerCase().includes(q.toLowerCase()));
  const groups: [string, CredentialInfo[]][] = [
    ["Accounts", list.filter((c) => !c.env)],
    ["Dev", list.filter((c) => c.env === "dev")],
    ["Staging", list.filter((c) => c.env === "staging")],
    ["Prod", list.filter((c) => c.env === "prod")],
  ];
  const cur = sel ? list.find((c) => keyOf(c) === sel) : wide ? list[0] : undefined;
  const toolbar = (
    <>
      <Mg
        items={[
          {
            icon: "plus",
            label: "Add Credential",
            show: wide,
            onClick: () => setAdd(true),
            testId: "add-credential",
          },
        ]}
      />
      <SearchField value={q} onChange={setQ} />
    </>
  );
  return (
    <>
      <Tbar
        large={!wide && !cur}
        title={!wide && cur ? cur.name : "Credentials"}
        left={!wide && <Back to={cur ? "/credentials" : "/settings"} />}
        right={
          wide
            ? toolbar
            : !cur && (
                <Gb icon="plus" label="Add Credential" onClick={() => setAdd(true)} testId="add-credential" />
              )
        }
      />
      <div className="mcols">
        {/* Nothing yet: one empty pane, no split. */}
        {groups.some(([, items]) => items.length > 0) && (
          <div
            className={`mlist ${cur && !wide ? "hide-mob" : ""}`}
            style={{ width: 300 }}
            data-testid="credential-list"
          >
            {groups
              .filter(([, items]) => items.length)
              .map(([env, items]) => (
                <div key={env}>
                  <div className="mh" style={wide ? { padding: "12px 10px 4px", fontSize: 11 } : undefined}>
                    {env}
                  </div>
                  <div className={wide ? undefined : "mrows"}>
                    {items.map((c) => {
                      const live = c.leases.filter((l) => Number(l.expiresMs) > now).length;
                      return (
                        <button
                          type="button"
                          key={keyOf(c)}
                          className={`mrow ${cur && keyOf(cur) === keyOf(c) ? "on" : ""}`}
                          style={{ alignItems: "center", width: "100%", textAlign: "left" }}
                          onClick={() => navigate(`/credentials/${encodeURIComponent(keyOf(c))}`)}
                          data-testid="credential-row"
                        >
                          <span className="col" style={{ minWidth: 0 }}>
                            <b className="mono" style={{ fontSize: 12.5 }}>
                              {c.name}
                            </b>
                            <small>
                              {kindName[c.kind] ?? c.kind} · {live ? `Leased to ${live}` : "Not in use"}
                            </small>
                          </span>
                        </button>
                      );
                    })}
                  </div>
                </div>
              ))}
          </div>
        )}
        {cur && (
          <div className={`mdet ${!sel && !wide ? "hide-mob" : ""}`}>
            <CredentialDetail c={cur} now={now} onChanged={creds.reload} />
          </div>
        )}
      </div>
      {add && (
        <AddCredentialSheet
          onClose={() => setAdd(false)}
          onSaved={(k) => {
            setAdd(false);
            creds.reload();
            navigate(`/credentials/${encodeURIComponent(k)}`);
          }}
        />
      )}
    </>
  );
}

function CredentialDetail({ c, now, onChanged }: { c: CredentialInfo; now: number; onChanged: () => void }) {
  const cl = useClient();
  const [edit, setEdit] = useState(false);
  const leases = c.leases.filter((l) => Number(l.expiresMs) > now);
  const revoke = async () => {
    await cl.request("credentialRevoke", { kind: c.kind, name: c.name, env: c.env, delete: false });
    toast("Leases revoked");
    onChanged();
  };
  const saveScope = async (patch: Partial<{ askEachTime: boolean }>) => {
    await cl.request("credentialSet", {
      kind: c.kind,
      name: c.name,
      env: c.env,
      provider: c.provider,
      value: "",
      expiresMs: 0n,
      machines: c.machines,
      agents: c.agents,
      leaseS: c.leaseS,
      askEachTime: patch.askEachTime ?? c.askEachTime,
    });
    onChanged();
  };
  return (
    <div className="col pdet" style={{ gap: 16, maxWidth: 640 }} data-testid="credential-detail">
      <div className="row" style={{ gap: 14 }}>
        <span className="col">
          <b className="mono" style={{ fontSize: 17 }}>
            {c.name}
          </b>
          <span className="l2" style={{ fontSize: 12 }}>
            {[kindName[c.kind] ?? c.kind, envWord[c.env]].filter(Boolean).join(" · ")}
            {c.hint && ` · ••••${c.hint}`}
          </span>
        </span>
        <span className="sp" />
        {leases.length > 0 && (
          <button type="button" className="mbtn dest" onClick={revoke} data-testid="revoke-all">
            Revoke All Leases
          </button>
        )}
      </div>
      <Grp head="Leases now" testId="leases">
        {leases.length ? (
          leases.map((l) => {
            const total = Number(l.expiresMs) - Number(l.issuedMs) || 1;
            return (
              <Meter
                key={l.run}
                label={[l.machineName, harnessName[l.harness] ?? l.harness, l.threadTitle]
                  .filter(Boolean)
                  .join(" · ")}
                value={minutesLeft(Number(l.expiresMs), now)}
                pct={((Number(l.expiresMs) - now) / total) * 100}
              />
            );
          })
        ) : (
          <MCell label="Not in use" />
        )}
      </Grp>
      <Grp head="Who can use it">
        <MCell
          label="Computers"
          value={c.machines.length ? c.machines.join(", ") : "All"}
          onClick={() => setEdit(true)}
          testId="scope-machines"
        />
        <MCell
          label="Agents"
          value={c.agents.length ? c.agents.map((a) => harnessName[a] ?? a).join(", ") : "All"}
          onClick={() => setEdit(true)}
        />
        <MCell label="Lease length" value={lengthLabel(c.leaseS)} onClick={() => setEdit(true)} />
        <MCell
          label="Ask each time"
          right={
            <Toggle
              on={c.askEachTime}
              label="Ask each time"
              onChange={(v) => void saveScope({ askEachTime: v })}
            />
          }
        />
      </Grp>
      {edit && (
        <ScopeSheet
          c={c}
          onClose={() => setEdit(false)}
          onSaved={() => {
            setEdit(false);
            onChanged();
          }}
        />
      )}
    </div>
  );
}

const types = [
  { kind: "api_key", label: "API Key", icon: "key" },
  { kind: "env_var", label: "Environment Variable", icon: "term" },
  { kind: "ssh_key", label: "SSH Key", icon: "lock" },
  { kind: "login", label: "Login", icon: "users" },
] as const;

interface Scope {
  machines: string[];
  agents: string[];
  leaseS: number;
  askEachTime: boolean;
}

function ScopeFields({ scope, set }: { scope: Scope; set: (s: Scope) => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const agents = useLoad((c) => c.call("agentList", {}, "agents"), []);
  const machines = fleet.machines.filter((m) => m.status === "approved");
  const harnesses = [...new Set((agents.data?.agents ?? []).map((a) => a.harness))];
  const tog = (list: string[], v: string, on: boolean) => (on ? [...list, v] : list.filter((x) => x !== v));
  return (
    <>
      <div className="grid2">
        <Grp head="Computers">
          {machines.map((m) => (
            <MCell
              key={m.id}
              label={m.name}
              right={
                <Toggle
                  on={!scope.machines.length || scope.machines.includes(m.name)}
                  label={m.name}
                  onChange={(on) =>
                    set({
                      ...scope,
                      machines: tog(
                        scope.machines.length ? scope.machines : machines.map((x) => x.name),
                        m.name,
                        on,
                      ),
                    })
                  }
                />
              }
            />
          ))}
        </Grp>
        <Grp head="Agents">
          {harnesses.map((h) => (
            <MCell
              key={h}
              label={harnessName[h] ?? h}
              right={
                <Toggle
                  on={!scope.agents.length || scope.agents.includes(h)}
                  label={harnessName[h] ?? h}
                  onChange={(on) =>
                    set({ ...scope, agents: tog(scope.agents.length ? scope.agents : harnesses, h, on) })
                  }
                />
              }
            />
          ))}
        </Grp>
      </div>
      <Grp head="Lease">
        <MCell
          label="Lease length"
          right={
            <Popup
              label="Lease length"
              value={String(scope.leaseS || 3600)}
              options={leaseLengths}
              onChange={(v) => set({ ...scope, leaseS: Number(v) })}
            />
          }
        />
        <MCell
          label="Ask each time"
          right={
            <Toggle
              on={scope.askEachTime}
              label="Ask each time"
              onChange={(v) => set({ ...scope, askEachTime: v })}
            />
          }
        />
      </Grp>
    </>
  );
}

function ScopeSheet({
  c,
  onClose,
  onSaved,
}: {
  c: CredentialInfo;
  onClose: () => void;
  onSaved: () => void;
}) {
  const cl = useClient();
  const [scope, setScope] = useState<Scope>({
    machines: c.machines,
    agents: c.agents,
    leaseS: c.leaseS,
    askEachTime: c.askEachTime,
  });
  return (
    <Sheet title={c.name} onClose={onClose}>
      <ScopeFields scope={scope} set={setScope} />
      <SheetFoot
        onBack={onClose}
        primary="Save"
        onPrimary={async () => {
          await cl.request("credentialSet", {
            kind: c.kind,
            name: c.name,
            env: c.env,
            provider: c.provider,
            value: "",
            expiresMs: 0n,
            ...scope,
          });
          onSaved();
        }}
      />
    </Sheet>
  );
}

/** Add a Credential: type and environment, name and value, then who can lease it. */
export function AddCredentialSheet({
  initialKind,
  onClose,
  onSaved,
}: {
  initialKind?: string;
  onClose: () => void;
  onSaved: (key: string) => void;
}) {
  const cl = useClient();
  const [step, setStep] = useState(0);
  const [env, setEnv] = useState(1);
  const [kind, setKind] = useState(initialKind ?? "api_key");
  const [name, setName] = useState("");
  const [value, setValue] = useState("");
  const [user, setUser] = useState("");
  const [show, setShow] = useState(false);
  const [scope, setScope] = useState<Scope>({ machines: [], agents: [], leaseS: 3600, askEachTime: false });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const envValue = ["dev", "staging", "prod"][env - 1] ?? "dev";
  const save = async () => {
    setBusy(true);
    setErr("");
    try {
      const v = kind === "login" ? `${user}\n${value}` : value;
      await cl.request("credentialSet", {
        kind,
        name: name.trim(),
        env: envValue,
        provider: "",
        value: v,
        expiresMs: 0n,
        ...scope,
      });
      toast("Credential saved");
      onSaved(`${kind}:${name.trim()}:${envValue}`);
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Sheet title="Add a Credential" onClose={onClose} steps={{ count: 3, current: step }}>
      <div className="col" style={{ gap: 14 }} data-testid="add-credential-sheet">
        {step === 0 && (
          <>
            <Field label="Environment">
              <div style={{ width: 300 }}>
                <Segmented
                  options={["Dev", "Staging", "Prod"]}
                  selected={env - 1}
                  onSelect={(i) => setEnv(i + 1)}
                  label="Environment"
                />
              </div>
            </Field>
            <Grp head="Type">
              {types.map((t) => (
                <PickCell
                  key={t.kind}
                  label={
                    <span className="row" style={{ gap: 10 }}>
                      <Icon name={t.icon} size="s" />
                      {t.label}
                    </span>
                  }
                  on={kind === t.kind}
                  onPick={() => setKind(t.kind)}
                  testId={`type-${t.kind}`}
                />
              ))}
            </Grp>
          </>
        )}
        {step === 1 && (
          <>
            <Field label="Name">
              <input
                className="field-in mono"
                aria-label="Name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder={
                  kind === "api_key" ? "openrouter/api-key" : kind === "env_var" ? "GITHUB_TOKEN" : ""
                }
                data-testid="cred-name"
                // biome-ignore lint/a11y/noAutofocus: first field of the step
                autoFocus
              />
            </Field>
            {kind === "login" && (
              <Field label="Username">
                <input
                  className="field-in"
                  aria-label="Username"
                  value={user}
                  onChange={(e) => setUser(e.target.value)}
                />
              </Field>
            )}
            <Field
              label={
                kind === "api_key"
                  ? "Key"
                  : kind === "login"
                    ? "Password"
                    : kind === "ssh_key"
                      ? "Private key"
                      : "Value"
              }
            >
              {kind === "ssh_key" ? (
                <textarea
                  className="field-in mono"
                  style={{ height: 120, padding: 10 }}
                  aria-label="Private key"
                  value={value}
                  onChange={(e) => setValue(e.target.value)}
                  data-testid="cred-value"
                />
              ) : (
                <span className="field-in row" style={{ display: "flex", alignItems: "center", gap: 8 }}>
                  <input
                    className="mono"
                    style={{ flex: 1, minWidth: 0 }}
                    type={show ? "text" : "password"}
                    aria-label="Value"
                    value={value}
                    onChange={(e) => setValue(e.target.value)}
                    data-testid="cred-value"
                  />
                  <button
                    type="button"
                    aria-label={show ? "Hide" : "Show"}
                    onClick={() => setShow(!show)}
                    style={{ color: "var(--l2)" }}
                  >
                    <Icon name="eye" size="xs" />
                  </button>
                </span>
              )}
            </Field>
          </>
        )}
        {step === 2 && <ScopeFields scope={scope} set={setScope} />}
        {err && <p className="err">{err}</p>}
        <SheetFoot
          back={step ? "Back" : "Cancel"}
          onBack={() => (step ? setStep(step - 1) : onClose())}
          primary={step === 2 ? "Save Credential" : "Continue"}
          disabled={step === 1 && (!name.trim() || !value.trim())}
          busy={busy}
          onPrimary={() => (step === 2 ? void save() : setStep(step + 1))}
        />
      </div>
    </Sheet>
  );
}
