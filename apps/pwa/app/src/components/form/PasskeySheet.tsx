import { stepped } from "@app/client";
import { Button, Sheet } from "@app/ui";
import { type ReactNode, useState } from "react";

export function PasskeySheet({
  title,
  question,
  note,
  testId,
  send,
  onClose,
}: {
  title: string;
  question: string;
  note?: ReactNode;
  testId: string;
  send: () => Promise<unknown>;
  onClose: () => void;
}) {
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const go = async () => {
    setBusy(true);
    setErr("");
    try {
      await stepped(send);
      onClose();
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Sheet
      title={title}
      onClose={onClose}
      width={360}
      testId={`${testId}-sheet`}
      foot={
        <Button main wide onClick={() => void go()} disabled={busy} testId={`${testId}-continue`}>
          Continue with Passkey
        </Button>
      }
    >
      <p className="q asks">{question}</p>
      {note && <p className="note center-text">{note}</p>}
      {err && <p className="note red center-text">{err}</p>}
    </Sheet>
  );
}
