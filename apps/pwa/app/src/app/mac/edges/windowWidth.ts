import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { rootZoom } from "../../../lib/window/textSize.ts";
import { TIGHT } from "../pane.ts";
import { Rest } from "./rest.ts";

const zoomed = (inner: number) => inner / rootZoom();
const tight = (inner: number) => zoomed(inner) < TIGHT;

/** How wide the window is. While you drag its edge that is only told to `moves`, before the next picture. The window is
 *  rendered once it rests, or at once when it has room for other columns, and `moves` hears that it is `done`. */
export function useWindowWidth(moves: (win: number, done: boolean) => void): number {
  const [inner, setInner] = useState(() => window.innerWidth);
  const now = useRef(moves);
  const was = useRef(inner);
  useLayoutEffect(() => {
    now.current = moves;
  });
  useLayoutEffect(() => now.current(zoomed(inner), true), [inner]);
  useEffect(() => {
    const rest = new Rest();
    const resized = () => {
      const [from, to] = [was.current, window.innerWidth];
      if (to === from) return;
      was.current = to;
      rest.stops();
      if (tight(to) !== tight(from)) return setInner(to);
      now.current(zoomed(to), false);
      rest.after(() => setInner(to));
    };
    window.addEventListener("resize", resized);
    return () => {
      rest.stops();
      window.removeEventListener("resize", resized);
    };
  }, []);
  return zoomed(inner);
}
