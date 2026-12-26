import { asGhost, cx } from "@app/ui";
import { isValidElement, type ReactNode, useCallback, useLayoutEffect, useRef, useState } from "react";
import { plays } from "../../lib/window/motion.ts";

const GONE = 260;

const same = (a: ReactNode, b: ReactNode) =>
  isValidElement(a) && isValidElement(b) ? a.type === b.type && a.key === b.key : a === b;

/** Another page stands at once, and the one before it fades away over it. */
export function Swap({ children }: { children: ReactNode }) {
  const [at, setAt] = useState<{ n: number; now: ReactNode; was?: ReactNode }>({ n: 0, now: children });
  const gone = useCallback(() => setAt((x) => ({ ...x, was: undefined })), []);
  if (at.now !== children)
    setAt(
      same(at.now, children)
        ? { ...at, now: children }
        : { n: at.n + 1, now: children, was: plays() ? at.now : undefined },
    );
  return (
    <>
      <Place key={at.n} came={at.n > 0} under={!!at.was}>
        {at.now}
      </Place>
      {at.was && (
        <Place key={at.n - 1} came={at.n > 1} onGone={gone}>
          {at.was}
        </Place>
      )}
    </>
  );
}

interface PlaceProps {
  children: ReactNode;
  came: boolean;
  under?: boolean;
  onGone?: () => void;
}

function Place({ children, came, under, onGone }: PlaceProps) {
  const el = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    if (!onGone || !el.current) return;
    asGhost(el.current);
    const t = setTimeout(onGone, GONE);
    return () => clearTimeout(t);
  }, [onGone]);
  return (
    <div ref={el} className={cx("place", came && "came", under && "under", onGone && "goes")}>
      {children}
    </div>
  );
}
