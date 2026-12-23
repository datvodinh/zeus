import { addPasskey, newRecoveryCodes } from "@app/client";
import { Button } from "@app/ui";
import { useState } from "react";
import { Intro } from "./Intro.tsx";
import { RecoveryCodes } from "./RecoveryCodes.tsx";
import { useTries } from "./useTries.ts";

export function AddPasskeyStep({ onDone }: { onDone: () => void }) {
  const [codes, setCodes] = useState<string[]>();
  const { error, busy, run } = useTries();
  const get = (send: () => Promise<{ recoveryCodes?: string[] | null }>) =>
    run(async () => {
      const r = await send();
      if (r.recoveryCodes?.length) setCodes(r.recoveryCodes);
      else onDone();
    });
  if (codes) return <RecoveryCodes codes={codes} onContinue={onDone} />;
  return (
    <Intro
      testId="add-passkey-step"
      title="Add a passkey"
      words="Adding a machine or opening an editor asks for it."
      error={error}
      foot={
        <>
          <Button
            main
            wide
            disabled={busy}
            onClick={() => void get(() => addPasskey(undefined, navigator.platform))}
            testId="add-passkey"
          >
            Add a Passkey
          </Button>
          <Button clear wide disabled={busy} onClick={() => void get(newRecoveryCodes)} testId="no-passkey">
            Not on This Device
          </Button>
        </>
      }
    />
  );
}
