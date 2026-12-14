import { addPasskey, oauthURL, signOut } from "@app/client";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useAuth } from "../../hooks/useAuth.ts";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { toast } from "../../lib/toast.ts";

// The GitHub sign-in, and the repository access it gave: the token git uses, which is not a connection (D23).
function GitHubRow() {
  const { auth } = useAuth();
  const cl = useClient();
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), []);
  const [asking, setAsking] = useState(false);
  const token = (creds.data?.credentials ?? []).some((c) => c.kind === "github_token");
  const remove = async () => {
    try {
      await cl.request("credentialRevoke", { kind: "github_token", name: "github", delete: true });
      toast("Repository access removed");
    } catch (e) {
      toast((e as Error).message);
    }
    setAsking(false);
    creds.reload();
  };
  const label = token ? (
    <span className="col">
      <span>GitHub</span>
      <small className="l2" data-testid="github-access">
        {auth.github || "GitHub"} · Repository access
      </small>
    </span>
  ) : (
    "GitHub"
  );
  return (
    <>
      <MCell
        label={label}
        right={
          token ? (
            <button
              type="button"
              className="mbtn dest"
              style={{ marginLeft: "auto" }}
              onClick={() => setAsking(true)}
              data-testid="github-remove-access"
            >
              Remove Access
            </button>
          ) : auth.github ? (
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
      {asking && (
        <div className="col" style={{ gap: 8, padding: "10px 14px" }} data-testid="confirm-github">
          <b>Remove repository access?</b>
          <p className="l2" style={{ margin: 0 }}>
            Agents can no longer push with your GitHub token until you sign in with GitHub again.
          </p>
          <div className="row" style={{ gap: 8 }}>
            <button
              type="button"
              className="mbtn dest"
              onClick={() => void remove()}
              data-testid="confirm-github-yes"
            >
              Remove Access
            </button>
            <button type="button" className="mbtn" onClick={() => setAsking(false)}>
              Cancel
            </button>
          </div>
        </div>
      )}
    </>
  );
}

export function Accounts() {
  const { auth, refresh } = useAuth();
  const [codes, setCodes] = useState<string[]>([]);
  return (
    <>
      <Grp head="Sign in">
        <MCell label="Email" value={auth.email || "—"} />
        <GitHubRow />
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
