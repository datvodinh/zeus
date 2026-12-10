import { recoverPasskey } from "@app/client";
import { useState } from "react";
import { Onb } from "./Onb.tsx";
import { RecoveryCodes } from "./RecoveryCodes.tsx";

/** Opened from the link `mise run owner-link` printed: the owner who lost their passkey adds a new one. */
export function RecoverScreen({ token, onDone }: { token: string; onDone: () => void }) {
  const [codes, setCodes] = useState<string[] | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const add = async () => {
    setBusy(true);
    setErr("");
    try {
      const r = await recoverPasskey(token);
      if (r.recoveryCodes?.length) setCodes(r.recoveryCodes);
      else onDone();
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  if (codes) return <RecoveryCodes codes={codes} onContinue={onDone} />;
  return (
    <Onb
      testId="recover"
      title="Add a New Passkey"
      foot={
        <>
          <span className="sp" />
          <button
            type="button"
            className="mbtn pri lg"
            disabled={busy}
            onClick={add}
            data-testid="recover-add"
          >
            Add Passkey
          </button>
        </>
      }
    >
      <p className="l2" style={{ lineHeight: "22px" }}>
        This link from the server adds a passkey for the broker's owner and signs you in. It works once, for
        10 minutes.
      </p>
      {err && (
        <p className="err" data-testid="error">
          {err}
        </p>
      )}
    </Onb>
  );
}
