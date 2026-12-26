import { cx } from "@app/ui";
import { type CSSProperties, type HTMLAttributes, type ReactNode, type RefObject, useRef } from "react";
import { useHere } from "../../hooks/page/useHere.ts";
import { useLeaves } from "../../hooks/page/useLeaves.ts";
import { PlaceContext } from "../../hooks/page/usePlace.ts";
import { useWay } from "../../hooks/page/useWay.ts";

export function Turning({ at, children }: { at: number; children: ReactNode }) {
  const way = useWay(at);
  return (
    <PlaceContext.Provider value="embedded">
      <TabPage key={at} way={way} style={{ "--turn": way } as CSSProperties}>
        {children}
      </TabPage>
    </PlaceContext.Provider>
  );
}

interface TabPageProps extends HTMLAttributes<HTMLDivElement> {
  way: number;
  ref?: RefObject<HTMLDivElement | null>;
}

export function TabPage({ way, ref, className, ...rest }: TabPageProps) {
  const own = useRef<HTMLDivElement>(null);
  const el = ref ?? own;
  useHere(el);
  useLeaves(el);
  return <div ref={el} className={cx("tabbody", way !== 0 && "turns", className)} {...rest} />;
}
