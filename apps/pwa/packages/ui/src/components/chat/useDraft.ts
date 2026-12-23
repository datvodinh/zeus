import { useEffect, useRef, useState } from "react";
import { useDictation } from "./dictation.ts";

export interface DraftOptions {
  text?: string;
  onText?: (text: string) => void;
  onSend: (text: string) => Promise<void> | void;
  ready?: boolean;
}

export function useDraft({ text, onText, onSend, ready }: DraftOptions) {
  const [own, setOwn] = useState("");
  const draft = text ?? own;
  const latest = useRef(draft);
  useEffect(() => {
    latest.current = draft;
  });
  const setDraft = (t: string) => (onText ?? setOwn)(t);
  const [busy, setBusy] = useState(false);
  const dictation = useDictation((words) => {
    const d = latest.current;
    setDraft(d.trim() ? `${d.trimEnd()} ${words}` : words);
  });
  const send = async () => {
    const t = draft.trim();
    if ((!t && !ready) || busy) return;
    setBusy(true);
    try {
      await onSend(t);
      if (latest.current.trim() === t) setDraft("");
    } catch {
      return;
    } finally {
      setBusy(false);
    }
  };
  return { draft, setDraft, busy, send, dictation, full: !!draft.trim() || !!ready };
}
