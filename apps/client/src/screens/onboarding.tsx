// First run: Welcome, Sign In (Apple, GitHub, Email code; passkey as the second factor), Connect, Pair, New Project.
import {
  type AuthState,
  emailFinish,
  emailStart,
  oauthURL,
  passkeySignIn,
  stepUp,
  useRecoveryCode,
} from "@app/client";
import { Icon, Sheet, Toggle } from "@app/ui";
import { useEffect, useState } from "react";
import { Check, Grp, MCell, PickCell, Popup, SheetFoot } from "../kit.tsx";
import { harnessName, toast, useClient, useLoad, useView } from "../lib.tsx";
import { AddCredentialSheet } from "./credentials.tsx";
import { PairCommand } from "./machines.tsx";

declare const __PRODUCT__: string;

function Onb({
  title,
  children,
  foot,
  testId,
}: {
  title?: string;
  children: React.ReactNode;
  foot: React.ReactNode;
  testId: string;
}) {
  return (
    <div className="center-page dk">
      <div className="onb" data-testid={testId}>
        {title && <h1>{title}</h1>}
        {children}
        <div className="foot">{foot}</div>
      </div>
    </div>
  );
}

export function WelcomeScreen({ onContinue }: { onContinue: () => void }) {
  return (
    <Onb
      testId="welcome"
      foot={
        <>
          <span className="sp" />
          <button type="button" className="mbtn pri lg" onClick={onContinue}>
            Continue
          </button>
        </>
      }
    >
      <div className="col" style={{ alignItems: "center", marginTop: 110 }}>
        <span style={{ fontSize: 44, fontWeight: 800, letterSpacing: -1.2 }}>{__PRODUCT__}</span>
      </div>
    </Onb>
  );
}

export function SignInScreen({
  auth,
  setup,
  initialError,
  onBack,
  onSignedIn,
}: {
  auth: AuthState;
  setup?: string;
  initialError: string;
  onBack?: () => void;
  onSignedIn: () => void;
}) {
  const [email, setEmail] = useState("");
  const [sent, setSent] = useState(false);
  const [code, setCode] = useState("");
  const [err, setErr] = useState(initialError);
  const [busy, setBusy] = useState(false);
  const run = async (f: () => Promise<void>) => {
    setBusy(true);
    setErr("");
    try {
      await f();
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const start = () =>
    run(async () => {
      await emailStart(email.trim(), setup);
      setSent(true);
    });
  const finish = () =>
    run(async () => {
      await emailFinish(email.trim(), code.trim());
      onSignedIn();
    });
  return (
    <Onb
      testId="signin"
      title="Sign In"
      foot={
        <>
          {sent ? (
            <button type="button" className="mbtn lg" onClick={() => (setSent(false), setCode(""))}>
              Back
            </button>
          ) : (
            onBack && (
              <button type="button" className="mbtn lg" onClick={onBack}>
                Back
              </button>
            )
          )}
          <span className="sp" />
          {sent ? (
            <button
              type="button"
              className="mbtn pri lg"
              disabled={busy || code.trim().length < 6}
              onClick={finish}
              data-testid="email-finish"
            >
              Sign In
            </button>
          ) : (
            <button
              type="button"
              className="mbtn lg"
              disabled={busy || !email.includes("@")}
              onClick={start}
              data-testid="email-start"
            >
              Continue with Email
            </button>
          )}
        </>
      }
    >
      <form
        className="stack"
        style={{ marginTop: 30 }}
        onSubmit={(e) => {
          e.preventDefault();
          if (sent) void finish();
          else if (email.includes("@")) void start();
        }}
      >
        {!sent && auth.providers.apple && (
          <a className="mbtn pri lg" href={oauthURL("apple", { setup })} data-testid="apple">
            <Icon name="apple" size="xs" />
            Sign in with Apple
          </a>
        )}
        {!sent && auth.providers.github && (
          <a className="mbtn lg" href={oauthURL("github", { setup })} data-testid="github">
            Continue with GitHub
          </a>
        )}
        {!sent ? (
          <input
            type="email"
            aria-label="Email address"
            placeholder="Email address"
            autoComplete="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            style={{ marginTop: auth.providers.apple || auth.providers.github ? 10 : 0 }}
            data-testid="email"
          />
        ) : (
          <>
            <span className="l2" style={{ textAlign: "center" }}>
              {email}
            </span>
            <input
              inputMode="numeric"
              autoComplete="one-time-code"
              aria-label="Code"
              placeholder="Code"
              maxLength={6}
              value={code}
              onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
              className="mono"
              style={{ textAlign: "center", letterSpacing: 6 }}
              data-testid="code"
              // biome-ignore lint/a11y/noAutofocus: the code field is the only thing to do here
              autoFocus
            />
          </>
        )}
        {err && (
          <p className="err" data-testid="error">
            {err}
          </p>
        )}
        <button type="submit" hidden />
      </form>
    </Onb>
  );
}

/** The second factor after a provider sign-in, when the owner has a passkey. */
export function PasskeyStep({ onDone }: { onDone: () => void }) {
  const [err, setErr] = useState("");
  const [recover, setRecover] = useState(false);
  const [code, setCode] = useState("");
  const go = async () => {
    setErr("");
    try {
      if (recover) await useRecoveryCode(code.trim());
      else await passkeySignIn();
      onDone();
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  return (
    <Onb
      testId="passkey"
      title="Confirm It’s You"
      foot={
        <>
          <button type="button" className="mbtn lg" onClick={() => setRecover(!recover)}>
            {recover ? "Use Passkey" : "Use Recovery Code"}
          </button>
          <span className="sp" />
          <button type="button" className="mbtn pri lg" onClick={go} data-testid="passkey-go">
            Continue
          </button>
        </>
      }
    >
      <div className="stack" style={{ marginTop: 30 }}>
        {recover && (
          <input
            aria-label="Recovery code"
            placeholder="Recovery code"
            className="mono"
            value={code}
            onChange={(e) => setCode(e.target.value)}
          />
        )}
        {err && <p className="err">{err}</p>}
      </div>
    </Onb>
  );
}

const ok = (
  <span className="v row" style={{ gap: 6 }} data-testid="connected">
    Connected <Icon name="check" size="s" />
  </span>
);

/** Connect AI: subscriptions first (Claude token; ChatGPT signs in per machine), API key as fallback, then GitHub. */
export function ConnectScreen({ onContinue }: { onContinue: () => void }) {
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), []);
  const [sheet, setSheet] = useState<"" | "claude" | "key">("");
  const has = (kind: string) => creds.data?.credentials.some((c) => c.kind === kind) ?? false;
  return (
    <Onb
      testId="connect"
      title="Connect"
      foot={
        <>
          <span className="sp" />
          <button type="button" className="mbtn pri lg" onClick={onContinue} data-testid="continue">
            Continue
          </button>
        </>
      }
    >
      <ConnectGroups has={has} onAdd={setSheet} />
      {sheet === "claude" && (
        <ClaudeTokenSheet onClose={() => setSheet("")} onSaved={() => (setSheet(""), creds.reload())} />
      )}
      {sheet === "key" && (
        <AddCredentialSheet
          initialKind="api_key"
          onClose={() => setSheet("")}
          onSaved={() => (setSheet(""), creds.reload())}
        />
      )}
    </Onb>
  );
}

export function ConnectGroups({
  has,
  onAdd,
}: {
  has: (kind: string) => boolean;
  onAdd: (s: "claude" | "key") => void;
}) {
  const add = (s: "claude" | "key", testId: string) => (
    <button
      type="button"
      className="mbtn"
      style={{ marginLeft: "auto" }}
      onClick={() => onAdd(s)}
      data-testid={testId}
    >
      Add…
    </button>
  );
  return (
    <div className="col" style={{ gap: 14, marginTop: 10 }}>
      <Grp head="Subscriptions">
        <MCell
          label="Claude"
          right={has("claude_token") ? ok : add("claude", "add-claude")}
          testId="claude"
        />
        <MCell label="ChatGPT" value="Per machine" />
      </Grp>
      <Grp head="Fallback">
        <MCell label="API key" right={has("api_key") ? ok : add("key", "add-key")} testId="api-key" />
      </Grp>
      <Grp>
        <MCell label="GitHub" right={has("github_token") ? ok : <GitHubConnect />} testId="github-row" />
      </Grp>
    </div>
  );
}

function GitHubConnect() {
  const [auth, setAuth] = useState<{ github: boolean } | null>(null);
  useEffect(() => {
    void fetch("/v1/auth/state")
      .then((r) => r.json())
      .then((s: AuthState) => setAuth({ github: s.providers.github }));
  }, []);
  const [paste, setPaste] = useState(false);
  if (!auth) return null;
  if (auth.github)
    return (
      <a
        className="mbtn"
        style={{ marginLeft: "auto" }}
        href={oauthURL("github", { connect: true })}
        data-testid="connect-github"
      >
        Connect
      </a>
    );
  return (
    <>
      <button
        type="button"
        className="mbtn"
        style={{ marginLeft: "auto" }}
        onClick={() => setPaste(true)}
        data-testid="connect-github"
      >
        Add…
      </button>
      {paste && (
        <TokenSheet
          title="GitHub"
          kind="github_token"
          onClose={() => setPaste(false)}
          onSaved={() => location.reload()}
        />
      )}
    </>
  );
}

function ClaudeTokenSheet({ onClose, onSaved }: { onClose: () => void; onSaved: () => void }) {
  return <TokenSheet title="Claude" kind="claude_token" onClose={onClose} onSaved={onSaved} />;
}

function TokenSheet({
  title,
  kind,
  onClose,
  onSaved,
}: {
  title: string;
  kind: string;
  onClose: () => void;
  onSaved: () => void;
}) {
  const c = useClient();
  const [v, setV] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  return (
    <Sheet title={title} onClose={onClose}>
      <div className="row" style={{ gap: 12 }}>
        <input
          className="field-in mono"
          type="password"
          aria-label="Token"
          placeholder={kind === "claude_token" ? "claude setup-token" : "Token"}
          value={v}
          onChange={(e) => setV(e.target.value)}
          data-testid="token"
        />
      </div>
      {err && <p className="err">{err}</p>}
      <SheetFoot
        onBack={onClose}
        primary="Save"
        disabled={!v.trim()}
        busy={busy}
        onPrimary={async () => {
          setBusy(true);
          try {
            await c.request("credentialSet", {
              kind,
              name: "",
              env: "",
              provider: "",
              value: v.trim(),
              expiresMs: 0n,
              machines: [],
              agents: [],
              leaseS: 0,
              askEachTime: false,
            });
            toast(`${title} connected`);
            onSaved();
          } catch (e) {
            setErr((e as Error).message);
          } finally {
            setBusy(false);
          }
        }}
      />
    </Sheet>
  );
}

/** Pair a computer: OS, one command with its code, waiting, then approve it. */
export function PairScreen({ onBack, onContinue }: { onBack: () => void; onContinue: () => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const approved = fleet.machines.filter((m) => m.status === "approved");
  return (
    <Onb
      testId="pair"
      title="Pair a Computer"
      foot={
        <>
          <button type="button" className="mbtn lg" onClick={onBack}>
            Back
          </button>
          <span className="sp" />
          {approved.length === 0 && (
            <button type="button" className="mbtn lg" onClick={onContinue} data-testid="pair-later">
              Pair Later
            </button>
          )}
          <button
            type="button"
            className="mbtn pri lg"
            disabled={approved.length === 0}
            style={approved.length ? undefined : { opacity: 0.4 }}
            onClick={onContinue}
            data-testid="continue"
          >
            Continue
          </button>
        </>
      }
    >
      {approved.length > 0 && (
        <Grp>
          {approved.map((m) => (
            <MCell key={m.id} label={m.name} right={<Check on />} />
          ))}
        </Grp>
      )}
      <PairFlow />
    </Onb>
  );
}

/** Command and code, waiting for the machine, then the approve step (environment and agents). */
export function PairFlow({ onApproved }: { onApproved?: (name: string) => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const pending = fleet.machines.find((m) => m.status === "pending");
  if (pending) return <ApproveMachine machine={pending} onApproved={onApproved} />;
  return <PairCommand />;
}

const envs = [
  { value: "dev", label: "Development" },
  { value: "staging", label: "Staging" },
  { value: "prod", label: "Production" },
];

export function ApproveMachine({
  machine,
  onApproved,
  footer = true,
}: {
  machine: { id: string; name: string; os: string; arch: string; harnesses: string[]; env: string };
  onApproved?: (name: string) => void;
  footer?: boolean;
}) {
  const c = useClient();
  const [env, setEnv] = useState(machine.env || "dev");
  const offered = (
    machine.harnesses.length ? machine.harnesses : ["claude-code", "codex", "computer-use"]
  ).filter((h) => h !== "script");
  const [on, setOn] = useState<string[]>(offered.filter((h) => h !== "codex"));
  const [err, setErr] = useState("");
  const decide = async (decision: "approve" | "revoke") => {
    try {
      if (decision === "approve" && env === "prod") await stepUp();
      await c.request("machineDecide", {
        machine: machine.id,
        decision,
        env: decision === "approve" ? env : "",
        harnesses: decision === "approve" ? on : [],
      });
      if (decision === "approve") {
        toast(`${machine.name} is ready`);
        onApproved?.(machine.name);
      }
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  return (
    <div className="col" style={{ gap: 14 }} data-testid="approve-machine">
      <span className="col">
        <b style={{ fontSize: 15 }}>{machine.name}</b>
        <span className="l2" style={{ fontSize: 12 }}>
          {[machine.os, machine.arch].filter(Boolean).join(" · ")}
        </span>
      </span>
      <Grp head="Environment">
        {envs.map((e) => (
          <PickCell
            key={e.value}
            label={e.label}
            on={env === e.value}
            onPick={() => setEnv(e.value)}
            testId={`env-${e.value}`}
          />
        ))}
      </Grp>
      <Grp head="Agents to install">
        {offered.map((h) => (
          <MCell
            key={h}
            label={harnessName[h] ?? h}
            right={
              <Toggle
                on={on.includes(h)}
                label={harnessName[h] ?? h}
                onChange={(x) => setOn(x ? [...on, h] : on.filter((y) => y !== h))}
              />
            }
          />
        ))}
      </Grp>
      {err && <p className="err">{err}</p>}
      {footer && (
        <div className="row" style={{ gap: 8 }}>
          <button
            type="button"
            className="mbtn lg dest"
            onClick={() => decide("revoke")}
            data-testid="reject"
          >
            Reject
          </button>
          <span className="sp" />
          <button
            type="button"
            className="mbtn pri lg"
            onClick={() => decide("approve")}
            data-testid="approve-add"
          >
            Approve and Add
          </button>
        </div>
      )}
    </div>
  );
}

/** New Project: name, repositories, machines and environment. */
export function NewProjectSheet({
  onCreated,
  onClose,
  standalone,
}: {
  onCreated: (id: string) => void;
  onClose: () => void;
  standalone?: boolean;
}) {
  const c = useClient();
  const repos = useLoad((c) => c.call("repoList", {}, "repos"), []);
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const [name, setName] = useState("");
  const [picked, setPicked] = useState<string[] | null>(null);
  const [machine, setMachine] = useState("all");
  const [env, setEnv] = useState("dev");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const list = repos.data?.repos ?? [];
  const sel = picked ?? [];
  const machines = fleet.machines.filter((m) => m.status === "approved");
  const body = (
    <>
      <Grp>
        <MCell
          label="Name"
          right={
            <input
              className="field-in"
              aria-label="Name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              data-testid="project-name"
              // biome-ignore lint/a11y/noAutofocus: first field of the sheet
              autoFocus
            />
          }
        />
      </Grp>
      {list.length > 0 && (
        <Grp head="Repositories">
          {list.map((r) => (
            <button
              type="button"
              key={r}
              className="mcell"
              style={{ width: "100%", textAlign: "left" }}
              role="checkbox"
              aria-checked={sel.includes(r)}
              onClick={() => setPicked(sel.includes(r) ? sel.filter((x) => x !== r) : [...sel, r])}
            >
              <Icon name="pr" size="s" />
              <span>{r}</span>
              <Check on={sel.includes(r)} />
            </button>
          ))}
        </Grp>
      )}
      <Grp>
        <MCell
          label="Machines"
          right={
            <Popup
              label="Machines"
              value={machine}
              onChange={setMachine}
              options={[
                { value: "all", label: "All" },
                ...machines.map((m) => ({ value: m.id, label: m.name })),
              ]}
            />
          }
        />
        <MCell
          label="Environment"
          right={
            <Popup
              label="Environment"
              value={env}
              onChange={setEnv}
              options={[
                { value: "dev", label: "Dev" },
                { value: "staging", label: "Staging" },
                { value: "prod", label: "Prod" },
              ]}
              testId="project-env"
            />
          }
        />
      </Grp>
      {err && <p className="err">{err}</p>}
      <SheetFoot
        onBack={onClose}
        primary="Create Project"
        disabled={!name.trim()}
        busy={busy}
        onPrimary={async () => {
          setBusy(true);
          try {
            const r = await c.call(
              "projectCreate",
              {
                name: name.trim(),
                instructions: "",
                repos: sel,
                machines: machine === "all" ? [] : [machine],
                env,
              },
              "project",
            );
            onCreated(r.project?.id ?? "");
          } catch (e) {
            setErr((e as Error).message);
          } finally {
            setBusy(false);
          }
        }}
      />
    </>
  );
  if (standalone)
    return (
      <div className="onb" data-testid="new-project-sheet">
        <h1>New Project</h1>
        <div className="col" style={{ gap: 14 }}>
          {body}
        </div>
      </div>
    );
  return (
    <Sheet title="New Project" onClose={onClose}>
      <div className="col" style={{ gap: 14 }} data-testid="new-project-sheet">
        {body}
      </div>
    </Sheet>
  );
}
