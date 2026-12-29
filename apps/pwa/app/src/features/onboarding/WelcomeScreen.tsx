import { type AuthState, addPasskey } from "@app/client";
import { useState } from "react";
import { EmailSheet } from "./EmailSheet.tsx";
import { GateScreen } from "./gate/GateScreen.tsx";
import { waysOf } from "./gate/ways.ts";
import { useTries } from "./useTries.ts";
import { canPasskey, noPasskeyHere } from "./words.ts";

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
    <GateScreen
      testId="welcome"
      ways={waysOf({
        auth,
        setup,
        passkey: { go: () => void claim(), testId: "claim-passkey" },
        onEmail: () => setMailing(true),
      })}
      busy={busy}
      error={error}
      note={canPasskey() || email || github ? undefined : noPasskeyHere}
    >
      {mailing && <EmailSheet setup={setup} onSignedIn={onSignedIn} onClose={() => setMailing(false)} />}
    </GateScreen>
  );
}
