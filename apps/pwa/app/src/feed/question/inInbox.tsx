import type { ReactNode } from "react";
import { Dock, type Down } from "../../components/chrome/Dock.tsx";
import type { MoreItem } from "../../components/chrome/MoreMenu.tsx";

export interface InInbox {
  ask: ReactNode;
  left: ReactNode;
  menu: MoreItem[];
}

export function InboxDock({ scroll, ask }: { scroll: Down; ask: ReactNode }) {
  return (
    <Dock scroll={scroll}>
      <div className="glass dock asks">{ask}</div>
    </Dock>
  );
}
