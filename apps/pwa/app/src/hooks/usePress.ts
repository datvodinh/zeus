import { useEffect, useRef } from "react";

/**
 * Runs `act` each time a toolbar button's press count goes up while the page is shown. A count the page finds when it
 * opens (a press made on another tab or before it was opened) does nothing, so coming back never reopens a sheet.
 */
export function usePress(count: number, act: () => void) {
  const seen = useRef(count);
  const latest = useRef(act);
  useEffect(() => {
    latest.current = act;
  });
  useEffect(() => {
    if (count === seen.current) return;
    seen.current = count;
    if (count) latest.current();
  }, [count]);
}
