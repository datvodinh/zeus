import { stepped } from "@app/client";
import { Icon, type IconName, Sheet } from "@app/ui";
import { type ReactNode, useState } from "react";

/** Asks before a change that confirms with your passkey, sends it, and closes once the broker took it. */
export function PasskeySheet({
  title,
  icon,
  note,
  testId,
  send,
  onClose,
}: {
  title: string;
  icon?: IconName;
  /** What Continue also says yes to, under the title. */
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
    <Sheet title={title} onClose={onClose} detent="partial">
      <div className="col rsheet" data-testid={`${testId}-sheet`}>
        {icon && (
          <span className="l2">
            <Icon name={icon} size="l" />
          </span>
        )}
        {note && <p className="l2">{note}</p>}
        {err && <p className="err">{err}</p>}
        <button
          type="button"
          className="mbtn pri lg"
          onClick={() => void go()}
          disabled={busy}
          data-testid={`${testId}-continue`}
        >
          Continue with Passkey
        </button>
        <button type="button" className="mbtn lg" onClick={onClose} data-testid={`${testId}-cancel`}>
          Cancel
        </button>
      </div>
    </Sheet>
  );
}
