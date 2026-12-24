import { emailFinish, emailStart } from "@app/client";
import { Button, Sheet } from "@app/ui";
import { useState } from "react";
import { useTries } from "./useTries.ts";

export function EmailSheet({
  setup,
  onSignedIn,
  onClose,
}: {
  setup?: string;
  onSignedIn: () => void;
  onClose: () => void;
}) {
  const [email, setEmail] = useState("");
  const [sent, setSent] = useState("");
  const [code, setCode] = useState("");
  const { error, busy, run } = useTries();
  const ready = sent ? code.length === 6 : email.includes("@");
  const next = () =>
    run(async () => {
      if (!sent) {
        await emailStart(email.trim(), setup);
        setSent(email.trim());
        return;
      }
      await emailFinish(sent, code);
      onSignedIn();
    });
  return (
    <Sheet
      title={sent ? "Code" : "Email"}
      onClose={onClose}
      onBack={sent ? () => (setSent(""), setCode("")) : undefined}
      foot={
        <Button
          main
          wide
          disabled={!ready || busy}
          onClick={() => void next()}
          testId={sent ? "email-finish" : "email-start"}
        >
          {sent ? "Sign In" : "Send Me a Code"}
        </Button>
      }
      testId="email-sheet"
    >
      <form
        className="stepin"
        key={sent ? "code" : "email"}
        onSubmit={(e) => {
          e.preventDefault();
          if (ready && !busy) void next();
        }}
      >
        {sent ? (
          <>
            <p className="lead t-sub t2">It went to {sent}.</p>
            <input
              className="field code-in"
              inputMode="numeric"
              autoComplete="one-time-code"
              aria-label="Code"
              placeholder="Code"
              maxLength={6}
              value={code}
              onChange={(e) => setCode(e.target.value.replaceAll(/\D/g, ""))}
              autoFocus
              data-testid="code"
            />
          </>
        ) : (
          <input
            className="field"
            type="email"
            aria-label="Email address"
            placeholder="Email address"
            autoComplete="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            autoFocus
            data-testid="email"
          />
        )}
        {error && (
          <p className="note red" role="alert" data-testid="email-error">
            {error}
          </p>
        )}
      </form>
    </Sheet>
  );
}
