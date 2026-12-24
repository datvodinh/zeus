// The lines you asked a thread about, waiting in its input bar until you send or drop them.
import type { QuoteVm } from "@app/client";
import { mapStore, put, useStore } from "./store.ts";

export type Quote = QuoteVm & { text: string };

const held = mapStore<Quote>();

export const holdQuote = (thread: string, q: Quote | null) => put(held, thread, q ?? undefined);

export const useQuote = (thread: string): Quote | undefined => useStore(held).get(thread);

export function quoteLines(q: { startLine: number; endLine: number }) {
  return q.startLine === q.endLine ? `${q.startLine}` : `${q.startLine}–${q.endLine}`;
}
