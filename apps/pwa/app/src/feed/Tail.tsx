import { cx, type Look } from "@app/ui";
import type { ReactNode } from "react";
import { Face } from "../components/glass/index.ts";
import { unfolding } from "../hooks/page/useStickToBottom.ts";
import { type Now, useSteady } from "./now.ts";

export interface TailProps {
  now: Now;
  look: Look;
  open?: boolean;
  onOpen?: () => void;
  children?: ReactNode;
}

export function Tail({ now, look, open, onOpen, children }: TailProps) {
  const s = useSteady(now);
  const inside = (
    <>
      <Face look={{ ...look, item: s.item }} mood={s.mood} hand={!!s.item} />
      {s.words && (
        <span className="aw one" data-testid="presence">
          {s.words}
        </span>
      )}
    </>
  );
  if (onOpen && s.live)
    return (
      <button
        type="button"
        className="alive live"
        aria-expanded={open}
        onClick={(e) => {
          unfolding(e.currentTarget);
          onOpen();
        }}
        data-testid="tail"
        data-mood={s.mood}
      >
        {inside}
      </button>
    );
  return (
    <div className={cx("alive", s.live && "live")} data-testid="tail" data-mood={s.mood}>
      {inside}
      {children}
    </div>
  );
}
