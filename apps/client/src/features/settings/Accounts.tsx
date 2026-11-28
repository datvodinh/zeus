import { addPasskey, oauthURL, signOut } from "@app/client";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useAuth } from "../../hooks/useAuth.ts";
import { toast } from "../../lib/toast.ts";

export function Accounts() {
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
