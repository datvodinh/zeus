import { cx, type Look } from "@app/ui";
import { type ReactNode, useState } from "react";
import { Face } from "../components/glass/index.ts";
import { unfolding } from "../hooks/page/useStickToBottom.ts";
import { type Now, useSteady } from "./now.ts";

interface TailProps {
  now: Now;
  look: Look;
  open?: boolean;
  onOpen?: () => void;
  children?: ReactNode;
}

export function Tail({ now, look, open, onOpen, children }: TailProps) {
  const { now: s, is } = useSteady(now);
  const [last, setLast] = useState(s);
  if (s.mood && s !== last) setLast(s);
  if (!s.words) return null;
  return (
    <div className={cx("alive", s.mood && "live", is)} data-testid="tail" data-mood={s.mood}>
      <span className="mochi">
        <Face look={{ ...look, item: last.item }} mood={s.mood} hand={!!last.item} />
      </span>
      {onOpen && s.mood ? (
        <button
          type="button"
          className="aw one"
          aria-expanded={open}
          onClick={(e) => {
            unfolding(e.currentTarget);
            onOpen();
          }}
          data-testid="presence"
        >
          {s.words}
        </button>
      ) : (
        <span className="aw one" data-testid="presence">
          {s.words}
        </span>
      )}
      {children}
    </div>
  );
}
