import { useEffect, useRef, useState } from "react";

type ToastT = { text: string; action?: string; onAction?: () => void; id: number };

const toastListeners = new Set<(t: ToastT | null) => void>();

let toastSeq = 0;

export function toast(text: string, action?: string, onAction?: () => void) {
  const t = { text, action, onAction, id: ++toastSeq };
  for (const f of toastListeners) f(t);
}

export function hideToast() {
  for (const f of toastListeners) f(null);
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
