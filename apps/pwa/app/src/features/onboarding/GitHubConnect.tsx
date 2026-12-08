import { type AuthState, oauthURL } from "@app/client";
import { Sheet } from "@app/ui";
import { useEffect, useState } from "react";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { toast } from "../../lib/toast.ts";

/** Connect GitHub: its sign-in where the server has one set up, a pasted token where it has not. */
export function GitHubConnect() {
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
      {paste && <TokenSheet onClose={() => setPaste(false)} onSaved={() => location.reload()} />}
    </>
  );
}

function TokenSheet({ onClose, onSaved }: { onClose: () => void; onSaved: () => void }) {
  const c = useClient();
  const [v, setV] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  return (
    <Sheet title="GitHub" onClose={onClose}>
      <div className="row" style={{ gap: 12 }}>
        <input
          className="field-in mono"
          type="password"
          aria-label="Token"
          placeholder="Token"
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
              kind: "github_token",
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
            toast("GitHub connected");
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
