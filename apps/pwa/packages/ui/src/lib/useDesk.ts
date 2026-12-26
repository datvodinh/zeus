import { useSyncExternalStore } from "react";

const query = "(min-width: 700px)";
const list = () => (typeof matchMedia === "function" ? matchMedia(query) : null);

function subscribe(tell: () => void) {
  const mq = list();
  mq?.addEventListener("change", tell);
  return () => mq?.removeEventListener("change", tell);
}

export const deskNow = (): boolean => list()?.matches ?? false;

export const useDesk = (): boolean => useSyncExternalStore(subscribe, deskNow);
