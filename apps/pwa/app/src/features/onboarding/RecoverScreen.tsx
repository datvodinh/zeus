import { recoverPasskey } from "@app/client";
import { Button } from "@app/ui";
import { useState } from "react";
import { Intro } from "./Intro.tsx";
import { RecoveryCodes } from "./RecoveryCodes.tsx";
import { useTries } from "./useTries.ts";

export function RecoverScreen({ token, onDone }: { token: string; onDone: () => void }) {
  const [codes, setCodes] = useState<string[]>();
  const { error, busy, run } = useTries();
  const add = () =>
    run(async () => {
      const r = await recoverPasskey(token);
      if (r.recoveryCodes?.length) setCodes(r.recoveryCodes);
      else onDone();
    });
  if (codes) return <RecoveryCodes codes={codes} onContinue={onDone} />;
  return (
    <Intro
      testId="recover"
      title="Add a new passkey"
      words="The link you opened signs you in once, for 10 minutes."
      error={error}
      foot={
        <Button main wide disabled={busy} onClick={() => void add()} testId="recover-add">
          Add a Passkey
        </Button>
      }
    />
  );
}
