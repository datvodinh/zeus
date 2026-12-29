import { type AuthState, addPasskey } from "@app/client";
import { useState } from "react";
import { EmailSheet } from "./EmailSheet.tsx";
import { Intro } from "./Intro.tsx";
import { useTries } from "./useTries.ts";
import { Ways } from "./Ways.tsx";
import { canPasskey, hello, noPasskeyHere } from "./words.ts";

export function WelcomeScreen({
  auth,
  setup,
  initialError = "",
  onClaimed,
  onSignedIn,
}: {
  auth: AuthState;
  setup: string;
  initialError?: string;
  onClaimed: (codes: string[]) => void;
  onSignedIn: () => void;
}) {
  const { email, github } = auth.providers;
  const [mailing, setMailing] = useState(false);
  const { error, busy, run } = useTries(initialError);
  const claim = () =>
    run(async () => {
      const r = await addPasskey(setup);
      onClaimed(r.recoveryCodes ?? []);
    });
  return (
    <Intro
      {...hello}
      testId="welcome"
      error={error || (canPasskey() || email || github ? "" : noPasskeyHere)}
      foot={
        <Ways
          auth={auth}
          setup={setup}
          busy={busy}
          onPasskey={() => void claim()}
          passkeyId="claim-passkey"
          onEmail={() => setMailing(true)}
        />
      }
    >
      {mailing && <EmailSheet setup={setup} onSignedIn={onSignedIn} onClose={() => setMailing(false)} />}
    </Intro>
  );
}
