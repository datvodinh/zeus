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
  const [still, setStill] = useState(false);
  if (open && !kept) setKept(true);
  if (!open && still) setStill(false);
  useEffect(() => {
    if (open ? still : !kept) return;
    const t = setTimeout(() => (open ? setStill(true) : setKept(false)), FOLDS);
    return () => clearTimeout(t);
  }, [open, kept, still]);
  if (!kept) return null;
  return (
    <div
      className={cx("unfold", open && "on", still && "still", className)}
      inert={!open}
      data-testid={testId}
    >
      <div>{children}</div>
    </div>
  );
}
