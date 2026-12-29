import { type AuthState, passkeySignIn } from "@app/client";
import { useState } from "react";
import { EmailSheet } from "./EmailSheet.tsx";
import { GateScreen } from "./gate/GateScreen.tsx";
import type { Door } from "./gate/useDoor.ts";
import { waysOf } from "./gate/ways.ts";
import { RecoverySheet } from "./RecoverySheet.tsx";
import { useTries } from "./useTries.ts";
import { canPasskey, noPasskeyHere } from "./words.ts";

export function SignInScreen({
  auth,
  initialError = "",
  door,
  comes,
  onSignedIn,
}: {
  auth: AuthState;
  initialError?: string;
  door?: Door;
  comes?: boolean;
  onSignedIn: () => void;
}) {
  const [sheet, setSheet] = useState<"" | "email" | "recovery">("");
  const { error, busy, run } = useTries(initialError);
  const { email, github } = auth.providers;
  const enter = () =>
    run(async () => {
      await passkeySignIn();
      onSignedIn();
    });
  const entered = () => {
    setSheet("");
    onSignedIn();
  };
  return (
    <GateScreen
      testId="signin"
      ways={waysOf({
        auth,
        passkey: { go: () => void enter(), testId: "passkey-signin" },
        onEmail: () => setSheet("email"),
        onRecovery: () => setSheet("recovery"),
      })}
      door={door}
      comes={comes}
      busy={busy}
      error={error}
      note={canPasskey() || email || github ? undefined : noPasskeyHere}
    >
      {sheet === "email" && <EmailSheet onSignedIn={entered} onClose={() => setSheet("")} />}
      {sheet === "recovery" && <RecoverySheet onSignedIn={entered} onClose={() => setSheet("")} />}
    </GateScreen>
  );
}
