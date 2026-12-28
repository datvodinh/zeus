import type { RemoteCodec, RemoteState, RemoteView } from "@app/client";
import { useEffect, useRef, useState } from "react";
import { useClient } from "../../../hooks/useClient.ts";
import { toast } from "../../../lib/toast.ts";
import { keepCodec, pickedCodec } from "./codec.ts";

/** How long you may be away from a computer you drive before it is handed back. */
const AWAY_MS = 120_000;

const say = (e: unknown) => toast((e as Error).message);

/** A computer's remote desktop as video while mounted. Leaving hands it back; so does the tab being hidden for two
 * minutes, and what you hold is let go as soon as it is hidden. */
export function useRemote(machine: string, driver: string | undefined) {
  const c = useClient();
  const [view, setView] = useState<RemoteView | null>(null);
  const [state, setState] = useState<RemoteState | null>(null);
  useEffect(() => {
    const v = c.openRemote(machine, setState, pickedCodec(machine));
    setView(v);
    setState(v.state);
    return () => v.close();
  }, [c, machine]);

  // Once H.264 shows a picture: a computer that shows none in it either may only be locked.
  const fellBack = state?.fellBack && state.phase === "live";
  useEffect(() => {
    if (fellBack) keepCodec(machine, "h264");
  }, [fellBack, machine]);

  useEffect(() => {
    if (!view) return;
    let away: ReturnType<typeof setTimeout> | undefined;
    const seen = () => {
      clearTimeout(away);
      if (document.visibilityState !== "hidden" || !view.state.driving) return;
      view.controls.release();
      away = setTimeout(() => {
        void view.handBack().catch(() => {});
        toast("Control ended after 2 min away");
      }, AWAY_MS);
    };
    document.addEventListener("visibilitychange", seen);
    return () => {
      clearTimeout(away);
      document.removeEventListener("visibilitychange", seen);
    };
  }, [view]);

  // Another of your apps took it and handed it back: this one no longer drives.
  const was = useRef(driver);
  useEffect(() => {
    if (was.current === "you" && driver !== "you") void view?.handBack().catch(() => {});
    was.current = driver;
  }, [driver, view]);

  return {
    state,
    controls: view?.controls,
    take: () => void view?.take().catch(say),
    handBack: () => void view?.handBack().catch(say),
    retry: () => view?.open(),
    /** The video in `codec`, and from now on on this device. */
    use: (codec: RemoteCodec) => {
      keepCodec(machine, codec);
      view?.use(codec);
    },
  };
}
