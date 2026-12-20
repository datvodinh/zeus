import type { ReactNode } from "react";
import { Mochi } from "../../components/mochi/Mochi.tsx";

declare const __PRODUCT__: string;

/** No project yet (the Mac's first run): Mochi says hello over "Welcome to <product>" and New Project, then the
 * Getting Started list while it has an item left. */
export function FirstRun({ onNewProject, start }: { onNewProject: () => void; start?: ReactNode }) {
  return (
    <div className="empty-scene first-run" data-testid="first-run">
      <Mochi state="hello" size={220} />
      <b className="t-welcome">Welcome to {__PRODUCT__}</b>
      <button type="button" className="mbtn pill" onClick={onNewProject} data-testid="first-new-project">
        New Project
      </button>
      {start}
    </div>
  );
}
