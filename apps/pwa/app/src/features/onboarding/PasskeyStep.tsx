import { passkeySignIn, useRecoveryCode } from "@app/client";
import { Button, Sheet } from "@app/ui";
import { useState } from "react";
import { Intro } from "./Intro.tsx";
import { useTries } from "./useTries.ts";

export function PasskeyStep({ onDone }: { onDone: () => void }) {
  const [recovers, setRecovers] = useState(false);
  const { error, busy, run } = useTries();
  const go = () =>
    run(async () => {
      await passkeySignIn();
      onDone();
    });
  return (
    <Intro
      testId="passkey"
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
      {recovers && <CodeSheet onDone={onDone} onClose={() => setRecovers(false)} />}
    </Intro>
  );
}

function CodeSheet({ onDone, onClose }: { onDone: () => void; onClose: () => void }) {
  const [code, setCode] = useState("");
  const { error, busy, run } = useTries();
  const go = () =>
    run(async () => {
      // oxlint-disable-next-line react-hooks/rules-of-hooks -- a request named use…, not a hook
      await useRecoveryCode(code.trim());
      onDone();
    });
  return (
    <Sheet
      title="Recovery Code"
      onClose={onClose}
      foot={
        <Button main wide disabled={!code.trim() || busy} onClick={() => void go()} testId="recovery-go">
          Sign In
        </Button>
      }
      testId="recovery-sheet"
    >
      <input
        className="field mono"
        aria-label="Recovery code"
        placeholder="Recovery code"
        autoComplete="off"
        autoCapitalize="none"
        spellCheck={false}
        value={code}
        onChange={(e) => setCode(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && code.trim() && !busy) void go();
        }}
        autoFocus
        data-testid="recovery-code"
      />
      {error && (
        <p className="note red" role="alert">
          {error}
        </p>
      )}
    </Sheet>
  );
}
