import { cx } from "@app/ui";
import type { CSSProperties, ReactNode } from "react";
import { useHere } from "../../hooks/page/useHere.ts";
import { PlaceContext } from "../../hooks/page/usePlace.ts";
import { useWay } from "../../hooks/page/useWay.ts";

export function Turning({ at, children }: { at: number; children: ReactNode }) {
  const way = useWay(at);
  const here = useHere<HTMLDivElement>(at);
  return (
    <PlaceContext.Provider value="embedded">
      <div
        key={at}
        ref={here}
        className={cx("tabbody", way !== 0 && "turns")}
        style={{ "--turn": way } as CSSProperties}
      >
        {children}
      </div>
    </PlaceContext.Provider>
  );
}
