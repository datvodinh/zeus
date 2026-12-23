import { type AuthState, passkeySignIn } from "@app/client";
import { useState } from "react";
import { EmailSheet } from "./EmailSheet.tsx";
import { Intro } from "./Intro.tsx";
import { useTries } from "./useTries.ts";
import { Ways } from "./Ways.tsx";
import { canPasskey, hello, noPasskeyHere } from "./words.ts";

export function SignInScreen({
  auth,
  initialError = "",
  onSignedIn,
}: {
  auth: AuthState;
  initialError?: string;
  onSignedIn: () => void;
}) {
  const [mailing, setMailing] = useState(false);
  const { error, busy, run } = useTries(initialError);
  const enter = () =>
    run(async () => {
      await passkeySignIn();
      onSignedIn();
    });
  return (
    <Intro
      {...hello}
      testId="signin"
      error={error || (canPasskey() || auth.providers.email ? "" : noPasskeyHere)}
      foot={
        <Ways
          auth={auth}
          busy={busy}
          onPasskey={() => void enter()}
          passkeyId="passkey-signin"
          onEmail={() => setMailing(true)}
        />
      }
    >
      {mailing && <EmailSheet onSignedIn={onSignedIn} onClose={() => setMailing(false)} />}
    </Intro>
  );
}
