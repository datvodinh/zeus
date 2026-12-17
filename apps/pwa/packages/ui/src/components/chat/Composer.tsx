import { type ReactNode, useEffect, useRef, useState } from "react";
import { Icon } from "../basics/Icon.tsx";
import { useSlide } from "./slide.ts";
import { useWriting } from "./writing.ts";

export function Composer({
  placeholder = "Message",
  onSend,
  disabled,
  above,
  accessory,
  text,
  onText,
  focusKey = 0,
  onEscape,
  plus,
  tray,
  ready,
}: {
  placeholder?: string;
  /** Rejecting keeps the words in the box. */
  onSend: (text: string) => Promise<void> | void;
  disabled?: boolean;
  /** What the message is about, over the text. */
  above?: ReactNode;
  /** A control at the end of the field, before Send (the model capsule). */
  accessory?: ReactNode;
  /** The words, when the screen keeps them (a draft per chat); otherwise the box keeps its own. */
  text?: string;
  onText?: (text: string) => void;
  /** Focuses the box each time it goes up (Reply, Edit). */
  focusKey?: number;
  /** Escape in the box: drop the reply or the edit. */
  onEscape?: () => void;
  /** The plus at the start of the field (its menu); without one the plus is only drawn. */
  plus?: ReactNode;
  /** The files going with the next message, over the text. */
  tray?: ReactNode;
  /** Something besides words goes with the message: Send works with no text. */
  ready?: boolean;
}) {
  const [own, setOwn] = useState("");
  const draft = text ?? own;
  const latest = useRef(draft);
  useEffect(() => {
    latest.current = draft;
  });
  const setDraft = (t: string) => (onText ?? setOwn)(t);
  const [busy, setBusy] = useState(false);
  const field = useRef<HTMLTextAreaElement>(null);
  const seen = useRef(focusKey);
  useEffect(() => {
    if (focusKey === seen.current) return;
    seen.current = focusKey;
    field.current?.focus();
  }, [focusKey]);
  const dictation = useDictation((words) => {
    const d = latest.current;
    setDraft(d.trim() ? `${d.trimEnd()} ${words}` : words);
  });
  const form = useRef<HTMLFormElement>(null);
  const writing = useWriting(form);
  const send = async () => {
    const t = draft.trim();
    if ((!t && !ready) || busy) return;
    setBusy(true);
    try {
      await onSend(t);
      // Words typed while it was on its way stay: only the text that went is cleared.
      if (latest.current.trim() === t) setDraft("");
    } catch {
      // A refused send was already told by the screen; the words stay to send again.
    } finally {
      setBusy(false);
    }
  };
  const wide = writing.on || dictation.on;
  useSlide(form, "writing", wide);
  const cls = ["composer glass", above || tray ? "tall" : "", wide ? "writing" : ""];
  return (
    <>
      <div className="cshade" aria-hidden="true" />
      <form
        ref={form}
        className={cls.filter(Boolean).join(" ")}
        onSubmit={(e) => {
          e.preventDefault();
          void send();
        }}
      >
        {tray && <div className="cabove ctray">{tray}</div>}
        {above && <div className="cabove">{above}</div>}
        {plus ?? (
          <span className="cplus" aria-hidden="true">
            <Icon name="plus" size="s" />
          </span>
        )}
        <textarea
          ref={field}
          aria-label={placeholder}
          placeholder={placeholder}
          value={draft}
          rows={1}
          disabled={disabled}
          onFocus={writing.start}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
              e.preventDefault();
              void send();
            }
            if (e.key === "Escape" && onEscape) onEscape();
          }}
        />
        {accessory}
        {dictation.can && (
          <button
            type="button"
            className={dictation.on ? "cmic on" : "cmic"}
            aria-label={dictation.on ? "Stop Dictation" : "Dictate"}
            aria-pressed={dictation.on}
            onClick={dictation.toggle}
            data-testid="dictate"
          >
            <Icon name="mic" size="s" />
          </button>
        )}
        <button
          type="submit"
          className="csend"
          aria-label="Send"
          disabled={busy || (!draft.trim() && !ready)}
        >
          <Icon name="up" size="s" />
        </button>
      </form>
    </>
  );
}

interface Recognition {
  continuous: boolean;
  interimResults: boolean;
  onresult:
    | ((e: { results: ArrayLike<ArrayLike<{ transcript: string }>>; resultIndex: number }) => void)
    | null;
  onend: (() => void) | null;
  start: () => void;
  stop: () => void;
}

/** The mic: the browser's speech recognition where it has one (the Apple apps use the system's dictation). */
function useDictation(heard: (words: string) => void) {
  const w = globalThis as unknown as {
    SpeechRecognition?: new () => Recognition;
    webkitSpeechRecognition?: new () => Recognition;
  };
  const Rec = w.SpeechRecognition ?? w.webkitSpeechRecognition;
  const [on, setOn] = useState(false);
  const rec = useRef<Recognition | null>(null);
  const toggle = () => {
    if (!Rec) return;
    if (rec.current) {
      rec.current.stop();
      return;
    }
    const r = new Rec();
    r.continuous = true;
    r.interimResults = false;
    r.onresult = (e) => {
      for (let i = e.resultIndex; i < e.results.length; i++) {
        const words = e.results[i]?.[0]?.transcript.trim();
        if (words) heard(words);
      }
    };
    r.onend = () => {
      rec.current = null;
      setOn(false);
    };
    rec.current = r;
    setOn(true);
    r.start();
  };
  return { can: !!Rec, on, toggle };
}
