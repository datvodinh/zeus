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
      {passkey && (
        <Button main wide disabled={busy} onClick={onPasskey} testId={passkeyId}>
          Continue with a Passkey
        </Button>
      )}
      {email && (
        <Button main={!passkey} clear={passkey} wide disabled={busy} onClick={onEmail} testId="use-email">
          {passkey ? "Use Email Instead" : "Continue with Email"}
        </Button>
      )}
      {github && (
        <a className="btn press clear wide" href={oauthURL("github", { setup })} data-testid="github">
          Continue with GitHub
        </a>
      )}
      {apple && (
        <a className="btn press clear wide" href={oauthURL("apple", { setup })} data-testid="apple">
          Continue with Apple
        </a>
      )}
    </>
  );
}
