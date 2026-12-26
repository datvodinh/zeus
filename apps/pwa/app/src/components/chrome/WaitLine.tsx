import type { ReactNode } from "react";
import { Face } from "../glass/index.ts";

export function WaitLine({ children, testId }: { children: ReactNode; testId: string }) {
  return (
    <p className="waiting t2 t-sub" role="status" data-testid={testId}>
      <Face mood="search" size={28} />
      {children}
    </p>
  );
}
