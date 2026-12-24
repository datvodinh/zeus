import { useRecoveryCode } from "@app/client";
import { Button, Sheet } from "@app/ui";
import { useState } from "react";
import { useTries } from "./useTries.ts";

export function RecoverySheet({ onSignedIn, onClose }: { onSignedIn: () => void; onClose: () => void }) {
  const [code, setCode] = useState("");
  const { error, busy, run } = useTries();
  const go = () =>
    run(async () => {
      // oxlint-disable-next-line react-hooks/rules-of-hooks -- a request named use…, not a hook
      await useRecoveryCode(code.trim());
      onSignedIn();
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
