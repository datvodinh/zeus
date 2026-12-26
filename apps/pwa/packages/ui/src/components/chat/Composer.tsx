import { type ReactNode, useEffect, useRef, useState } from "react";
import { cx } from "../../lib/cx.ts";
import { useDesk } from "../../lib/useDesk.ts";
import { Ends } from "./Ends.tsx";
import { useDraft } from "./useDraft.ts";
import { useGrow } from "./useGrow.ts";

export function Composer({
  placeholder = "Message",
  onSend,
  disabled,
  above,
  accessory,
  grows,
  text,
  onText,
  focusKey = 0,
  autoFocus,
  onEscape,
  plus,
  tray,
  ready,
  onStop,
  onListen,
  className,
}: {
  placeholder?: string;
  onSend: (text: string) => Promise<void> | void;
  disabled?: boolean;
  above?: ReactNode;
  accessory?: ReactNode;
  grows?: boolean;
  text?: string;
  onText?: (text: string) => void;
  focusKey?: number;
  autoFocus?: boolean;
  onEscape?: () => void;
  plus?: ReactNode;
  tray?: ReactNode;
  ready?: boolean;
  onStop?: () => void;
  onListen?: (on: boolean) => void;
  className?: string;
}) {
  const d = useDraft({ text, onText, onSend, ready });
  const listens = d.dictation.on;
  const phone = !useDesk();
  const [writes, setWrites] = useState(false);
  const tall = phone && !!grows && !!accessory && (writes || listens);
  useEffect(() => {
    if (!listens || !onListen) return;
    onListen(true);
    return () => onListen(false);
  }, [listens, onListen]);
  const field = useRef<HTMLTextAreaElement>(null);
  useGrow(field, d.draft);
  const seen = useRef(autoFocus ? -1 : focusKey);
  useEffect(() => {
    if (focusKey === seen.current) return;
    seen.current = focusKey;
    field.current?.focus();
  }, [focusKey]);
  return (
    <form
      className={cx("glass dock", className)}
      onSubmit={(e) => {
        e.preventDefault();
        void d.send();
      }}
    >
      {tray}
      {above}
      <div
        className={cx("line", !plus && "bare", grows && "grows", tall && "tall")}
        onMouseDown={(e) => {
          if (phone && e.target !== field.current) e.preventDefault();
        }}
      >
        {plus}
        <textarea
          ref={field}
          className="in"
          aria-label={placeholder}
          placeholder={placeholder}
          value={d.draft}
          rows={1}
          disabled={disabled}
          onChange={(e) => d.setDraft(e.target.value)}
          onFocus={() => setWrites(true)}
          onBlur={() => setWrites(false)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
              e.preventDefault();
              void d.send();
            }
            if (e.key === "Escape" && onEscape) onEscape();
          }}
        />
        {accessory}
        <Ends dictation={d.dictation} full={d.full} busy={d.busy} waits={tall} onStop={onStop} />
      </div>
    </form>
  );
}
