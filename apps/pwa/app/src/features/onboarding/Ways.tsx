import { type AuthState, oauthURL } from "@app/client";
import { Button } from "@app/ui";
import { canPasskey } from "./words.ts";

export function Ways({
  auth,
  setup,
  busy,
  onPasskey,
  passkeyId,
  onEmail,
}: {
  auth: AuthState;
  setup?: string;
  busy: boolean;
  onPasskey?: () => void;
  passkeyId?: string;
  onEmail: () => void;
}) {
  const passkey = !!onPasskey && canPasskey();
  const { email, github, apple } = auth.providers;
  return (
    <>
      {github && (
        <a className="btn press main wide" href={oauthURL("github", { setup })} data-testid="github">
          Continue with GitHub
        </a>
      )}
      {passkey && (
        <Button main={!github} clear={github} wide disabled={busy} onClick={onPasskey} testId={passkeyId}>
          Continue with a Passkey
        </Button>
      )}
      {email && (
        <Button
          main={!passkey && !github}
          clear={passkey || github}
          wide
          disabled={busy}
          onClick={onEmail}
          testId="use-email"
        >
          {passkey ? "Use Email Instead" : "Continue with Email"}
        </Button>
      )}
      {apple && (
        <a className="btn press clear wide" href={oauthURL("apple", { setup })} data-testid="apple">
          Continue with Apple
        </a>
      )}
    </>
  );
}
