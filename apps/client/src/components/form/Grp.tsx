import type { ReactNode } from "react";

export function Grp({ head, children, testId }: { head?: string; children: ReactNode; testId?: string }) {
  return (
    <div data-testid={testId}>
      {head && <div className="mh">{head}</div>}
      <div className="mgrp">{children}</div>
    </div>
  );
}
