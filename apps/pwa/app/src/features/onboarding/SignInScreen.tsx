import { type AuthState, passkeySignIn } from "@app/client";
import { Button } from "@app/ui";
import { useState } from "react";
import { EmailSheet } from "./EmailSheet.tsx";
import { Intro } from "./Intro.tsx";
import { RecoverySheet } from "./RecoverySheet.tsx";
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
  const [sheet, setSheet] = useState<"" | "email" | "recovery">("");
  const { error, busy, run } = useTries(initialError);
  const { email, github, apple } = auth.providers;
  const passkey = canPasskey();
  const enter = () =>
    run(async () => {
      await passkeySignIn();
      onSignedIn();
    });
  return (
    <Intro
      {...hello}
      testId="signin"
      error={error || (passkey || email || github ? "" : noPasskeyHere)}
      foot={
        <>
          <Ways
            auth={auth}
            busy={busy}
            onPasskey={() => void enter()}
            passkeyId="passkey-signin"
            onEmail={() => setSheet("email")}
          />
          {!email && !apple && (
            <Button
              main={!passkey && !github}
              clear={passkey || github}
              wide
              onClick={() => setSheet("recovery")}
              testId="use-recovery-code"
            >
              Use a Recovery Code
            </Button>
          )}
        </>
      }
    >
      {sheet === "email" && <EmailSheet onSignedIn={onSignedIn} onClose={() => setSheet("")} />}
      {sheet === "recovery" && <RecoverySheet onSignedIn={onSignedIn} onClose={() => setSheet("")} />}
    </Intro>
  );
}
