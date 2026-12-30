import { asGhost, cx } from "@app/ui";
import {
  type CSSProperties,
  isValidElement,
  type ReactNode,
  useCallback,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { StillContext } from "../../lib/store.ts";
import { goBack, keepTop } from "./tops.ts";

/** Behind another tab of the browser no fade ends, so the page before is gone by then at the latest. */
const GONE = 700;

interface Gone {
  n: number;
  page: ReactNode;
  held?: CSSProperties;
}

interface SwapProps {
  children: ReactNode;
  /** Where the page stands in the window, with all it inherits from there. */
  stands?: CSSProperties;
  /** The window has other columns now. The page before stays as it stood, so nothing of it is laid out or styled anew. */
  holds?: boolean;
  /** You come back to the page, so it is as far down as you left it. */
  back?: boolean;
}

const same = (a: ReactNode, b: ReactNode) =>
  isValidElement(a) && isValidElement(b) ? a.type === b.type && a.key === b.key : a === b;

/** Without animations, as in a test, nothing would fade. */
const fades = () => typeof Element.prototype.animate === "function";

/** Another page stands at once, and the one before it fades away over it. One that still fades goes on over both. */
export function Swap({ children, stands, holds, back }: SwapProps) {
  const [at, setAt] = useState<{ n: number; now: ReactNode; stands?: CSSProperties; gone: Gone[] }>({
    n: 0,
    now: children,
    stands,
    gone: [],
  });
  const gone = useCallback(
    (n: number) => setAt((x) => ({ ...x, gone: x.gone.filter((g) => g.n !== n) })),
    [],
  );
  if (at.now !== children)
    setAt(
      same(at.now, children)
        ? { ...at, now: children, stands }
        : {
            n: at.n + 1,
            now: children,
            stands,
            gone:
              at.now && fades()
                ? [{ n: at.n, page: at.now, held: holds ? at.stands : undefined }, ...at.gone]
                : [],
          },
    );
  const pages: Gone[] = [{ n: at.n, page: at.now }, ...at.gone];
  return pages.map(({ n, page, held }) =>
    n === at.n ? (
      <Place key={n} n={n} page={page} under={at.gone.length > 0} back={back} />
    ) : (
      <Place key={n} n={n} page={page} held={held} onGone={gone} />
    ),
  );
}

interface PlaceProps {
  n: number;
  page: ReactNode;
  under?: boolean;
  held?: CSSProperties;
  back?: boolean;
  onGone?: (n: number) => void;
}

function Place({ n, page, under, held, back, onGone }: PlaceProps) {
  const el = useRef<HTMLDivElement>(null);
  const now = useRef(page);
  const comes = useRef(back);
  const left = useRef(false);
  const [still] = useState(() => ({ now: false }));
  // oxlint-disable-next-line react/immutability -- a new value would render every part of the old page that reads it
  still.now = !!onGone;
  useLayoutEffect(() => {
    now.current = page;
  });
  useLayoutEffect(() => {
    const place = el.current;
    if (!place) return;
    if (comes.current) goBack(now.current, place);
    return () => {
      if (!left.current) keepTop(now.current, place);
    };
  }, []);
  useLayoutEffect(() => {
    const place = el.current;
    if (!onGone || !place) return;
    left.current = true;
    keepTop(now.current, place);
    asGhost(place);
    const ended = (e: AnimationEvent) => {
      if (e.target === place) onGone(n);
    };
    place.addEventListener("animationend", ended);
    const t = setTimeout(() => onGone(n), GONE);
    return () => {
      place.removeEventListener("animationend", ended);
      clearTimeout(t);
    };
  }, [onGone, n]);
  return (
    <div
      ref={el}
      className={cx("place", n > 0 && "came", under && "beneath", held && "parked", onGone && "goes")}
      style={held}
      inert={!!onGone}
      aria-hidden={!!onGone || undefined}
    >
      <StillContext.Provider value={still}>{page}</StillContext.Provider>
    </div>
  );
}
