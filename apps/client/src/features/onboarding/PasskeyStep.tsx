import { passkeySignIn, useRecoveryCode } from "@app/client";
import { useState } from "react";
import { Onb } from "./Onb.tsx";

/** The second factor after a provider sign-in, when the owner has a passkey. */
export function PasskeyStep({ onDone }: { onDone: () => void }) {
  const [err, setErr] = useState("");
  const [recover, setRecover] = useState(false);
  const [code, setCode] = useState("");
  const go = async () => {
    setErr("");
    try {
      // oxlint-disable-next-line react-hooks/rules-of-hooks -- a request named use…, not a hook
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
