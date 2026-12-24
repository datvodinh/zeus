import { useRef, useState } from "react";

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

export interface Dictation {
  can: boolean;
  on: boolean;
  toggle: () => void;
}

export function useDictation(heard: (words: string) => void): Dictation {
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
