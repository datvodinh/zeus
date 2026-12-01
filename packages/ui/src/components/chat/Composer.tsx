import { type ReactNode, useState } from "react";
import { Icon } from "../basics/Icon.tsx";

export function Composer({
  placeholder = "Message",
  onSend,
  disabled,
  above,
  accessory,
}: {
  placeholder?: string;
  onSend: (text: string) => Promise<void> | void;
  disabled?: boolean;
  /** What the message is about, over the text. */
  above?: ReactNode;
  /** A control at the end of the field, before Send (the model capsule). */
  accessory?: ReactNode;
}) {
  const [draft, setDraft] = useState("");
  const [busy, setBusy] = useState(false);
  const send = async () => {
    const t = draft.trim();
    if (!t || busy) return;
    setBusy(true);
    try {
      await onSend(t);
      setDraft("");
    } finally {
      setBusy(false);
    }
  };
  return (
    <form
      className={above ? "composer glass tall" : "composer glass"}
      onSubmit={(e) => {
        e.preventDefault();
        void send();
      }}
    >
      {above && <div className="cabove">{above}</div>}
      <span className="cplus" aria-hidden="true">
        <Icon name="plus" size="s" />
      </span>
      <textarea
        aria-label={placeholder}
        placeholder={placeholder}
        value={draft}
        rows={1}
        disabled={disabled}
        onChange={(e) => setDraft(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && !e.shiftKey) {
            e.preventDefault();
            void send();
          }
        }}
      />
      {accessory}
      {draft.trim() && (
        <button type="submit" className="csend" aria-label="Send" disabled={busy}>
          <Icon name="up" size="s" />
        </button>
      )}
    </form>
  );
}
