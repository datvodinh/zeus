import { useMemo, useSyncExternalStore } from "react";
import { usePlace } from "./usePlace.ts";

/** The window is wide (700 and up). */
export function useWideWindow(): boolean {
  const mq = useMemo(() => matchMedia("(min-width: 700px)"), []);
  return useSyncExternalStore(
    (f) => {
      mq.addEventListener("change", f);
      return () => mq.removeEventListener("change", f);
    },
    () => mq.matches,
  );
}

/**
 * A page lays itself out wide: the window is wide and the page is in the main column. In the pane beside the chat
 * (450, an iPhone's width) and inside a tab of the Overview, a page takes its iPhone layout, as the Mac app's pane
 * shows the iPhone's pages (mac-spec, The pane).
 */
export function useWide(): boolean {
  const wide = useWideWindow();
  const place = usePlace();
  return wide && place === "main";
}
