import { type AuthState, oauthURL } from "@app/client";
import { Icon, Sheet } from "@app/ui";
import { useEffect, useState } from "react";
import { AddCredentialSheet } from "../../components/credentials/AddCredentialSheet.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { toast } from "../../lib/toast.ts";
import { Onb } from "./Onb.tsx";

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
