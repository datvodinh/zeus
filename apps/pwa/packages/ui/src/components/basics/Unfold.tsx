import { type ReactNode, useEffect, useState } from "react";
import { cx } from "../../lib/cx.ts";

const FOLDS = 460;

export function Unfold({
  open,
  className,
  children,
  testId,
}: {
  open: boolean;
  className?: string;
  children: ReactNode;
  testId?: string;
}) {
  const [kept, setKept] = useState(open);
  if (open && !kept) setKept(true);
  useEffect(() => {
    if (open || !kept) return;
    const t = setTimeout(() => setKept(false), FOLDS);
    return () => clearTimeout(t);
  }, [open, kept]);
  if (!kept) return null;
  return (
    <div className={cx("unfold", open && "on", className)} inert={!open} data-testid={testId}>
      <div>{children}</div>
    </div>
  );
}
