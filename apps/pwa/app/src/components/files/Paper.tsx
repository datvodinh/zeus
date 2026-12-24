import { cx } from "@app/ui";
import { type CSSProperties, type ReactNode, useLayoutEffect, useRef, useState } from "react";

const DRAWN = 360;

export function Paper({
  className,
  testId,
  children,
}: {
  className?: string;
  testId?: string;
  children: ReactNode;
}) {
  const box = useRef<HTMLSpanElement>(null);
  const [k, setK] = useState(0.5);
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    const fit = () => el.clientWidth && setK(el.clientWidth / DRAWN);
    fit();
    if (typeof ResizeObserver === "undefined") return;
    const sized = new ResizeObserver(fit);
    sized.observe(el);
    return () => sized.disconnect();
  }, []);
  return (
    <span
      className={cx("paper", className)}
      ref={box}
      data-theme="light"
      aria-hidden="true"
      inert
      data-testid={testId}
    >
      <span className="drawn" style={{ "--scale": k } as CSSProperties}>
        {children}
      </span>
    </span>
  );
}
