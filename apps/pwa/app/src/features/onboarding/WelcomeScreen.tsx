import { type AuthState, addPasskey, oauthURL } from "@app/client";
import { Icon } from "@app/ui";
import { useState } from "react";
import { Mochi } from "../../components/mochi/Mochi.tsx";
import { Onb } from "./Onb.tsx";

declare const __PRODUCT__: string;

/** A browser that can make a passkey; one that cannot claims with email, GitHub or Apple. */
export const canPasskey = () => typeof window.PublicKeyCredential === "function";

/** What to do in a browser that has no passkeys, on a broker with no email sign-in. */
export const noPasskeyHere =
  "This browser cannot make or use a passkey. Open this page in a current Chrome, Safari, Edge or Firefox: on a computer that keeps no passkeys they offer to keep it on your phone, with a QR code.";

/** A broker with no owner, opened with its setup link: Create a Passkey claims it; email, GitHub and Apple below. */
export function WelcomeScreen({
  auth,
  setup,
  onEmail,
  onClaimed,
}: {
  auth: AuthState;
  setup: string;
  onEmail: () => void;
  onClaimed: (codes: string[]) => void;
}) {
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const passkey = canPasskey();
  const claim = async () => {
    setBusy(true);
    setErr("");
    try {
      const r = await addPasskey(setup);
      onClaimed(r.recoveryCodes ?? []);
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Onb testId="welcome" foot={null}>
      <div className="col" style={{ alignItems: "center", marginTop: 24, gap: 14, textAlign: "center" }}>
        <Mochi state="hello" size={160} />
        <h1>Welcome to {__PRODUCT__}</h1>
        <p className="l2" style={{ lineHeight: "22px" }}>
          Agents that work on your own computers. This broker is new: you're about to become its owner.
        </p>
      </div>
      <div className="stack" style={{ marginTop: 24 }}>
        {passkey && (
          <button
            type="button"
            className="mbtn pri lg"
            disabled={busy}
            onClick={claim}
            data-testid="claim-passkey"
          >
            Create a Passkey
          </button>
        )}
        {auth.providers.email && (
          <button type="button" className={`mbtn lg${passkey ? "" : " pri"}`} onClick={onEmail}>
            Continue with Email
          </button>
        )}
        {auth.providers.github && (
          <a className="mbtn lg" href={oauthURL("github", { setup })} data-testid="github">
            Continue with GitHub
          </a>
        )}
        {auth.providers.apple && (
          <a className="mbtn lg" href={oauthURL("apple", { setup })} data-testid="apple">
            <Icon name="apple" size="xs" />
            Sign in with Apple
          </a>
        )}
        {err && (
          <p className="err" data-testid="error">
            {err}
          </p>
        )}
        <p className="t-fn l3" style={{ textAlign: "center" }}>
          {passkey
            ? "The passkey stays on this device and signs you in from now on. No password, no code."
            : auth.providers.email
              ? "This browser cannot make a passkey: claim with email, and add a passkey later on another device."
              : noPasskeyHere}
        </p>
      </div>
    </Onb>
  );
}
