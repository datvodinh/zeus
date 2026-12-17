import type { ReactNode } from "react";
import { briefLines } from "./briefFold.ts";
import { Fold } from "./Fold.tsx";

/** The coordinator's brief in its gray bubble (design system 67). A long one shows six lines, fading into the
 * bubble, with Show more under them; Show less folds it again. One that fits, or is a line or two over, is whole. */
export function Brief({ label, children }: { label?: string; children: ReactNode }) {
  return (
    <div className="cbub" data-testid="thread-brief">
      {label && <div className="cbub-label">{label}</div>}
      <Fold lines={briefLines} className="ctext brief-text" testId="brief-text" moreId="brief-more">
        {children}
      </Fold>
    </div>
  );
}
