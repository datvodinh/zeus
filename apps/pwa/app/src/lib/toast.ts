import type { Look } from "@app/ui";
import { store, useStore } from "./store.ts";

interface Toast {
  id: number;
  text: string;
  action?: string;
  onAction?: () => void;
  look?: Look;
}

/** Where a page has its own place for it: the middle of the page, and how far from the foot of the window. */
export interface ToastSeat {
  x: number;
  low: number;
}

const shown = store<Toast | null>(null);
const seat = store<ToastSeat | null>(null);
let last = 0;
let timer: ReturnType<typeof setTimeout> | undefined;

export const useToast = (): Toast | null => useStore(shown);

export const useToastSeat = (): ToastSeat | null => useStore(seat);

export function seatToast(next: ToastSeat | null) {
  const now = seat.get();
  if (now?.x !== next?.x || now?.low !== next?.low) seat.set(next);
}

export function hideToast() {
  clearTimeout(timer);
  shown.set(null);
}

export function toast(text: string, action?: string, onAction?: () => void, look?: Look) {
  clearTimeout(timer);
  shown.set({ id: ++last, text, action, onAction, look });
  timer = setTimeout(hideToast, action ? 5000 : 4000);
}

/** Does what the toast on screen offers (Command Z on the desk). False when it offers nothing. */
export function takeToastAction(): boolean {
  const act = shown.get()?.onAction;
  if (!act) return false;
  hideToast();
  act();
  return true;
}
