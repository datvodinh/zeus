// The lines you asked a thread about, waiting in its input bar until you send or drop them.
import type { QuoteVm } from "@app/client";
import { useSyncExternalStore } from "react";

export type Quote = QuoteVm & { text: string };

const held = new Map<string, Quote>();
const listeners = new Set<() => void>();

export function holdQuote(thread: string, q: Quote | null) {
  if (q) held.set(thread, q);
  else held.delete(thread);
  for (const f of listeners) f();
}

export function useQuote(thread: string): Quote | undefined {
  return useSyncExternalStore(
    (f) => {
      listeners.add(f);
      return () => listeners.delete(f);
    },
    () => held.get(thread),
  );
}

export function quoteLines(q: { startLine: number; endLine: number }) {
  return q.startLine === q.endLine ? `${q.startLine}` : `${q.startLine}–${q.endLine}`;
}
