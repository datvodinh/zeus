import { stepped } from "@app/client";
import { Icon, type IconName, Sheet } from "@app/ui";
import { type ReactNode, useState } from "react";

/** Asks before a change that confirms with your passkey, sends it, and closes once the broker took it. */
export function PasskeySheet({
  title,
  icon,
  children,
  ready = true,
  testId,
  send,
  onClose,
}: {
  title: string;
  icon?: IconName;
  /** What Continue also says yes to, or what it needs from you; not ready keeps it off. */
  children?: ReactNode;
  ready?: boolean;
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
        {children}
        {err && <p className="err">{err}</p>}
        <button
          type="button"
          className="mbtn pri lg"
          onClick={() => void go()}
          disabled={busy || !ready}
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
