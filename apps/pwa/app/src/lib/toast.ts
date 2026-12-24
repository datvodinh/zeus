import { store, useStore } from "./store.ts";

interface Toast {
  id: number;
  text: string;
  action?: string;
  onAction?: () => void;
}

const shown = store<Toast | null>(null);
let last = 0;
let timer: ReturnType<typeof setTimeout> | undefined;

export const useToast = (): Toast | null => useStore(shown);

export function hideToast() {
  clearTimeout(timer);
  shown.set(null);
}

export function toast(text: string, action?: string, onAction?: () => void) {
  clearTimeout(timer);
  shown.set({ id: ++last, text, action, onAction });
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
