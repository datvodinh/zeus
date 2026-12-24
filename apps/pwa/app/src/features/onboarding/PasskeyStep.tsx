import { passkeySignIn, signOut } from "@app/client";
import { Button } from "@app/ui";
import { useState } from "react";
import { Intro } from "./Intro.tsx";
import { RecoverySheet } from "./RecoverySheet.tsx";
import { useTries } from "./useTries.ts";

export function PasskeyStep({ onDone }: { onDone: () => void }) {
  const [recovers, setRecovers] = useState(false);
  const { error, busy, run } = useTries();
  const go = () =>
    run(async () => {
      await passkeySignIn();
      onDone();
    });
  const leave = () =>
    run(async () => {
      await signOut();
      onDone();
    });
  return (
    <Intro
      testId="passkey"
      onBack={() => void leave()}
      title="Confirm it’s you"
      words="Your passkey finishes the sign-in."
      error={error}
      foot={
        <>
          <Button main wide disabled={busy} onClick={() => void go()} testId="passkey-go">
            Continue with a Passkey
          </Button>
          <Button clear wide onClick={() => setRecovers(true)} testId="use-recovery-code">
            Use a Recovery Code
          </Button>
        </>
      }
    >
      {recovers && <RecoverySheet onSignedIn={onDone} onClose={() => setRecovers(false)} />}
    </Intro>
  );
}
