import { useState } from "react";
import { Icon } from "../basics/Icon.tsx";

export function Composer({
  placeholder = "Message",
  onSend,
  disabled,
}: {
  placeholder?: string;
  onSend: (text: string) => Promise<void> | void;
  disabled?: boolean;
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
      className="composer glass"
      onSubmit={(e) => {
        e.preventDefault();
        void send();
      }}
    >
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
      {draft.trim() && (
        <button type="submit" className="csend" aria-label="Send" disabled={busy}>
          <Icon name="up" size="s" />
        </button>
      )}
    </form>
  );
}
