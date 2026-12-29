import { type ReactNode, useLayoutEffect, useRef } from "react";
import { moveApp } from "./moves.ts";
import type { Door } from "./useDoor.ts";

/** Holds the app while the sign-in window opens into it, over a slow light. */
export function Doorway({ door, children }: { door: Door; children: ReactNode }) {
  const inside = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    if (door === "enters" || door === "leaves") return moveApp(inside.current, door === "leaves");
  }, [door]);
  return (
    <>
      {door !== "in" && (
        <div className="gate-ground" aria-hidden="true">
          <i />
          <i />
        </div>
      )}
      <div className="inside" data-door={door} ref={inside} inert={door !== "in"}>
        {children}
      </div>
    </>
  );
}
