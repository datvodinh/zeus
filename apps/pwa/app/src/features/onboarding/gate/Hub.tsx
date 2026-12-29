import { type MouseEvent, useState } from "react";
import type { Way } from "./ways.ts";

const GITHUB =
  "M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0016 8c0-4.42-3.58-8-8-8z";

/** A click that opens the link somewhere else leaves this page as it is. */
export const staysHere = (e: MouseEvent) =>
  e.button === 0 && !e.metaKey && !e.ctrlKey && !e.shiftKey && !e.altKey;

/** The page's main button. It waits with the person, and draws the check when they are in. */
export function Hub({
  way,
  waits,
  done,
  onPress,
}: {
  way: Way;
  waits: string;
  done: boolean;
  onPress: () => void;
}) {
  const busy = done || !!waits;
  // What it waited for stays on it while it fades.
  const [last, setLast] = useState("");
  if (waits && waits !== last) setLast(waits);
  const shared = {
    className: "btn press main wide gate-hub",
    "aria-label": done ? "Signed in" : waits || way.label,
    "data-testid": way.testId,
    "data-busy": busy || undefined,
    "data-done": done || undefined,
  };
  const faces = (
    <>
      <span className="gate-face goes" aria-hidden="true">
        {way.github && (
          <svg viewBox="0 0 16 16" width="17" height="17">
            <path fill="currentColor" d={GITHUB} />
          </svg>
        )}
        {way.label}
      </span>
      <span className="gate-face waits" aria-hidden="true">
        {last}
      </span>
      <span className="gate-face yes" aria-hidden="true">
        <svg viewBox="0 0 20 20" width="20" height="20">
          <path pathLength="1" d="M4.5 10.6l3.7 3.7 7.3-8.2" />
        </svg>
      </span>
    </>
  );
  if (way.href)
    return (
      <a
        {...shared}
        href={way.href}
        aria-disabled={busy || undefined}
        onClick={(e) => (busy ? e.preventDefault() : staysHere(e) && onPress())}
      >
        {faces}
      </a>
    );
  return (
    <button {...shared} type="button" aria-disabled={busy || undefined} onClick={() => !busy && onPress()}>
      {faces}
    </button>
  );
}
