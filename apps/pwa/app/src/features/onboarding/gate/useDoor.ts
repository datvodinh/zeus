import { useCallback, useEffect, useState } from "react";
import { still } from "../../../lib/window/motion.ts";
import { seat, times } from "./moves.ts";

/** Where the window stands between the sign-in page and the app. */
export type Door = "rests" | "checks" | "enters" | "in" | "leaves";

/** Moves the window from the sign-in page into the app and back. `comes`: a provider has just sent the browser back.
 * `atGate`: the sign-in page is what shows while signed out. */
export function useDoor(signedIn: boolean | undefined, comes: boolean, atGate: boolean, onOut: () => void) {
  const [was, setWas] = useState(signedIn);
  const [stood, setStood] = useState(atGate);
  const [door, setDoor] = useState<Door>("rests");
  const [ready, setReady] = useState(false);
  const [drawn, setDrawn] = useState(false);
  if (signedIn !== was) {
    setWas(signedIn);
    const here = was === undefined ? comes : stood;
    if (signedIn) setDoor(here ? "checks" : "in");
    else if (door !== "rests") setDoor("leaves");
  } else if (stood !== atGate) setStood(atGate);

  useEffect(() => {
    if (door === "rests" || door === "in") return;
    const leave = seat() ? times.leave : times.fade;
    const ms = { checks: times.check, enters: times.enter, leaves: leave }[door];
    const late = setTimeout(
      () => {
        if (door === "checks") return setDrawn(true);
        setDoor(door === "enters" ? "in" : "rests");
        if (door === "leaves") onOut();
      },
      still() && door !== "checks" ? times.calm : ms,
    );
    return () => clearTimeout(late);
  }, [door, onOut]);
  useEffect(() => {
    if (door === "checks" && drawn && ready) setDoor("enters");
    if (door === "leaves" || door === "rests") {
      setDrawn(false);
      setReady(false);
    }
  }, [door, drawn, ready]);
  return { door, onReady: useCallback(() => setReady(true), []) };
}
