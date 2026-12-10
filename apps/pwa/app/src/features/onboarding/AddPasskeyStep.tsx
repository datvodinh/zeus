import { addPasskey, newRecoveryCodes } from "@app/client";
import { useState } from "react";
import { Onb } from "./Onb.tsx";
import { RecoveryCodes } from "./RecoveryCodes.tsx";

// Onboarding's passkey step for an owner who claimed another way: until a passkey exists every step-up passes.
// Not on This Device gives the recovery codes instead, and Getting started keeps the passkey item.
export function AddPasskeyStep({ onDone }: { onDone: () => void }) {
  const [codes, setCodes] = useState<string[] | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const run = async (f: () => Promise<{ recoveryCodes?: string[] | null }>) => {
    setBusy(true);
    setErr("");
    try {
      const r = await f();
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
      testId="add-passkey-step"
      title="Add a Passkey"
      foot={
        <>
          <button type="button" className="mbtn lg" disabled={busy} onClick={() => run(newRecoveryCodes)}>
            Not on This Device
          </button>
          <span className="sp" />
          <button
            type="button"
            className="mbtn pri lg"
            disabled={busy}
            onClick={() => run(() => addPasskey(undefined, navigator.platform))}
            data-testid="add-passkey"
          >
            Add Passkey
          </button>
        </>
      }
    >
      <p className="l2" style={{ lineHeight: "22px" }}>
        Approving a computer, opening an editor and other sensitive actions ask for it. It stays on this
        device or in your password manager.
      </p>
      {err && (
        <p className="err" data-testid="error">
          {err}
        </p>
      )}
    </Onb>
  );
}
