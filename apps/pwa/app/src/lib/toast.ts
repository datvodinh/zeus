import { useEffect, useRef, useState } from "react";

type ToastT = { text: string; action?: string; onAction?: () => void; id: number };

const toastListeners = new Set<(t: ToastT | null) => void>();

let toastSeq = 0;

// What the toast on screen offers (Undo) and until when, for Command Z.
let offered: { run: () => void; until: number } | null = null;

export function toast(text: string, action?: string, onAction?: () => void) {
  const t = { text, action, onAction, id: ++toastSeq };
  offered = action && onAction ? { run: onAction, until: Date.now() + 5000 } : null;
  for (const f of toastListeners) f(t);
}

export function hideToast() {
  offered = null;
  for (const f of toastListeners) f(null);
}

/** Does what the toast on screen offers, while it offers it (Command Z on the desk). False when it offers nothing. */
export function takeToastAction(): boolean {
  const o = offered;
  if (!o || Date.now() > o.until) return false;
  hideToast();
  o.run();
  return true;
}

export function useToast(): ToastT | null {
  const [t, setT] = useState<ToastT | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => {
    const f = (x: ToastT | null) => {
      setT(x);
      clearTimeout(timer.current);
      timer.current = setTimeout(() => setT(null), x?.action ? 5000 : 4000);
    };
    toastListeners.add(f);
    return () => {
      toastListeners.delete(f);
    };
  }, []);
  return t;
}
