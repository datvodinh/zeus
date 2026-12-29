import { addPasskey, oauthURL, stepUp } from "@app/client";
import { Button, Row, Rows, useDesk } from "@app/ui";
import { useState } from "react";
import { CodesSheet } from "../../components/backup/CodesSheet.tsx";
import { Face } from "../../components/glass/index.ts";
import { Confirm } from "../../components/overlays/Confirm.tsx";
import { useAuth } from "../../hooks/useAuth.ts";
import { useClient } from "../../hooks/useClient.ts";
import { credentials } from "../../hooks/useConnections.ts";
import { later, useLater } from "../../lib/later.ts";
import { toast } from "../../lib/toast.ts";
import { SignOut } from "./SignOut.tsx";

const token = "github-access";

function Connect({ to, name }: { to: "github" | "apple"; name: string }) {
  const connect = () =>
    stepUp().then(
      () => window.location.assign(oauthURL(to)),
      (e: Error) => toast(e.message),
    );
  return (
    <Button small onClick={() => void connect()} label={`Connect ${name}`} testId={`connect-${to}`}>
      Connect
    </Button>
  );
}

function GitHubAccess() {
  const c = useClient();
  const out = useLater();
  const has = credentials.useNow()?.some((x) => x.kind === "github_token");
  const [asks, setAsks] = useState(false);
  if (!has || out.has(token)) return null;
  const remove = () => {
    setAsks(false);
    later(token, "Removed", async () => {
      await c.request("credentialRevoke", { kind: "github_token", name: "github", delete: true });
      await credentials.read(c);
    });
  };
  return (
    <>
      <Row
        label="Repository access"
        right={
          <Button small onClick={() => setAsks(true)} testId="github-remove-access">
            Remove
          </Button>
        }
        testId="github-access"
      />
      {asks && (
        <Confirm
          ask="Remove repository access?"
          words="Agents can’t push with your GitHub token until you sign in with GitHub again."
          act="Remove"
          onAct={remove}
          onClose={() => setAsks(false)}
          testId="confirm-github"
          actId="confirm-github-yes"
        />
      )}
    </>
  );
}

export function Accounts() {
  const wide = useDesk();
  const { auth, refresh } = useAuth();
  const [codes, setCodes] = useState<string[]>([]);
  const add = async () => {
    try {
      const made = await addPasskey(undefined, navigator.platform);
      setCodes(made.recoveryCodes ?? []);
      await refresh();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  return (
    <>
      {wide && (
        <div className="who">
          <Face size={64} />
          <h1 className="t-name">{auth.name || auth.email}</h1>
        </div>
      )}
      <Rows>
        {auth.email && <Row label="Email" value={auth.email} />}
        {auth.github ? (
          <Row label="GitHub" value={auth.github} />
        ) : (
          auth.providers.github && <Row label="GitHub" right={<Connect to="github" name="GitHub" />} />
        )}
        <GitHubAccess />
        {auth.providers.apple &&
          (auth.apple ? (
            <Row label="Apple" value="Connected" />
          ) : (
            <Row label="Apple" right={<Connect to="apple" name="Apple" />} />
          ))}
      </Rows>
      <Rows>
        <Row label="Passkeys" value={auth.passkeys ?? 0} testId="passkeys" />
        <Row label="Add Passkey" onClick={() => void add()} className="lone" testId="add-passkey" />
      </Rows>
      <Rows>
        <Row label="Server" value={location.host} />
      </Rows>
      {wide && <SignOut />}
      {codes.length > 0 && <CodesSheet codes={codes} onSaved={() => setCodes([])} />}
    </>
  );
}
