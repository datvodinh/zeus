import { type AuthState, emailFinish, emailStart, oauthURL, passkeySignIn } from "@app/client";
import { Icon } from "@app/ui";
import { useState } from "react";
import { Onb } from "./Onb.tsx";
import { canPasskey, noPasskeyHere } from "./WelcomeScreen.tsx";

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
            auth.providers.email && (
              <button
                type="button"
                className="mbtn lg"
                disabled={busy || !email.includes("@")}
                onClick={start}
                data-testid="email-start"
              >
                Continue with Email
              </button>
            )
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
        {!sent && !auth.setup && canPasskey() && (
          <button
            type="button"
            className="mbtn pri lg"
            disabled={busy}
            onClick={() =>
              run(async () => {
                await passkeySignIn();
                onSignedIn();
              })
            }
            data-testid="passkey-signin"
          >
            Sign In with Passkey
          </button>
        )}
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
        {sent ? null : auth.providers.email ? (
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
          !canPasskey() && <p className="l2">{noPasskeyHere}</p>
        )}
        {sent && (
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
              onChange={(e) => setCode(e.target.value.replaceAll(/\D/g, ""))}
              className="mono"
              style={{ textAlign: "center", letterSpacing: 6 }}
              data-testid="code"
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
