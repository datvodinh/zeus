import { useMemo, useSyncExternalStore } from "react";

export function useWide(): boolean {
  const mq = useMemo(() => matchMedia("(min-width: 700px)"), []);
  return useSyncExternalStore(
    (f) => {
      mq.addEventListener("change", f);
      return () => mq.removeEventListener("change", f);
    },
    () => mq.matches,
  );
}
