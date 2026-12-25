import { cx } from "../../lib/cx.ts";
import { useDesk } from "../../lib/useDesk.ts";
import { Icon } from "../basics/Icon.tsx";
import type { Dictation } from "./dictation.ts";

export function Ends({
  dictation,
  full,
  busy,
  off,
  waits,
  onStop,
  small,
}: {
  dictation: Dictation;
  full: boolean;
  busy: boolean;
  off?: boolean;
  waits?: boolean;
  onStop?: () => void;
  small?: boolean;
}) {
  const size = useDesk() && small ? 15 : undefined;
  const speaks = dictation.can && (dictation.on || !onStop || full || waits);
  const sends = full || busy;
  return (
    <span className="ends">
      {speaks && (
        <button
          type="button"
          className={cx("round press dictate", dictation.on && "send wave")}
          aria-label={dictation.on ? "Stop Dictation" : "Dictate"}
          aria-pressed={dictation.on}
          title={dictation.on ? "Stop Dictation" : "Dictate"}
          onClick={dictation.toggle}
          data-testid="dictate"
        >
          {dictation.on ? (
            <>
              <i />
              <i />
              <i />
              <i />
              <i />
            </>
          ) : (
            <Icon name="mic" size={size} />
          )}
        </button>
      )}
      {sends || (!onStop && (waits || !dictation.can)) ? (
        <button
          type="submit"
          className={cx("round press send", !sends && waits && "idle")}
          aria-label="Send"
          title="Send"
          disabled={off || busy || !full}
        >
          <Icon name="up" weight={2.5} size={size} />
        </button>
      ) : (
        onStop && (
          <button
            type="button"
            className="round press stop"
            aria-label="Stop"
            title="Stop"
            onClick={onStop}
            data-testid="composer-stop"
          >
            <Icon name="stop" size={size} />
          </button>
        )
      )}
    </span>
  );
}
